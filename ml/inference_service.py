"""
fraud-sense/ml/inference_service.py
─────────────────────────────────────
Lightweight Flask microservice that serves the trained Random Forest model.

Endpoints:
  GET  /health   → liveness probe
  POST /predict  → {"features": [f1, f2, ..., f30]} → {"fraud_probability": float, "is_fraud": bool}

The input `features` vector must have exactly 30 values corresponding to
the processed columns (V1-V28 + scaled_Amount + scaled_Time) in the same
order produced by train_model.py.

Run:
    python inference_service.py          (dev)
    gunicorn -w 2 -b 0.0.0.0:5001 inference_service:app  (prod)
"""

import os
import sys
import logging

import joblib
import numpy as np
from flask import Flask, jsonify, request

# ── Configuration ─────────────────────────────────────────────────────────────
SCRIPT_DIR  = os.path.dirname(os.path.abspath(__file__))
MODEL_PATH  = os.path.join(SCRIPT_DIR, "fraud_model.pkl")
SCALER_PATH = os.path.join(SCRIPT_DIR, "scaler.pkl")
PORT        = int(os.environ.get("ML_PORT", 5001))
FEATURE_DIM = 30  # V1-V28 + Amount + Time (pre-scaling handled server-side)

# ── Logging ───────────────────────────────────────────────────────────────────
logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(levelname)s] %(message)s",
    datefmt="%Y-%m-%d %H:%M:%S",
)
logger = logging.getLogger(__name__)

# ── Model Loading ─────────────────────────────────────────────────────────────
def load_artifacts():
    """Load model and scaler once at startup, abort if missing."""
    for path, label in [(MODEL_PATH, "Model"), (SCALER_PATH, "Scaler")]:
        if not os.path.exists(path):
            logger.error("%s artifact not found: %s", label, path)
            logger.error("Run `python train_model.py` first to generate artefacts.")
            sys.exit(1)
    model  = joblib.load(MODEL_PATH)
    scaler = joblib.load(SCALER_PATH)
    logger.info("✅  Model  loaded from %s", MODEL_PATH)
    logger.info("✅  Scaler loaded from %s", SCALER_PATH)
    return model, scaler


MODEL, SCALER = load_artifacts()

# ── Flask App ─────────────────────────────────────────────────────────────────
app = Flask(__name__)


@app.get("/health")
def health():
    return jsonify({"status": "ok", "service": "fraud-sense-ml"}), 200


@app.post("/predict")
def predict():
    """
    Request body:
        { "features": [v1, v2, ..., v28, amount, time] }

    The features list must be exactly 30 floats:
        indices 0-27  → PCA components V1-V28
        index   28    → raw Amount  (will be scaled server-side)
        index   29    → raw Time    (will be scaled server-side)

    Response:
        { "fraud_probability": float, "is_fraud": bool }
    """
    payload = request.get_json(silent=True)
    if not payload or "features" not in payload:
        return jsonify({"error": "Missing 'features' key in JSON body"}), 400

    features = payload["features"]
    if not isinstance(features, list) or len(features) != FEATURE_DIM:
        return jsonify({
            "error": f"'features' must be a list of exactly {FEATURE_DIM} numbers"
        }), 422

    try:
        raw = np.array(features, dtype=float)
    except (ValueError, TypeError) as exc:
        return jsonify({"error": f"Non-numeric value in features: {exc}"}), 422

    # Scale Amount (index 28) and Time (index 29) using the saved scaler.
    # The scaler was fit on [Amount, Time]; here we recreate the correct
    # column order for transform: [[amount, time]].
    amount_time = raw[[28, 29]].reshape(1, -1)
    scaled_at   = SCALER.transform(amount_time)[0]

    # Reconstruct feature vector: V1-V28, scaled_Amount, scaled_Time
    processed = np.concatenate([raw[:28], scaled_at]).reshape(1, -1)

    proba     = MODEL.predict_proba(processed)[0][1]  # P(fraud)
    is_fraud  = bool(proba >= 0.5)

    logger.info("predict | prob=%.4f is_fraud=%s", proba, is_fraud)
    return jsonify({
        "fraud_probability": round(float(proba), 6),
        "is_fraud": is_fraud,
    })


@app.post("/predict/batch")
def predict_batch():
    """
    Request body:
        { "batch": [ [v1...v28, amount, time], ... ] }
    """
    payload = request.get_json(silent=True)
    if not payload or "batch" not in payload:
        return jsonify({"error": "Missing 'batch' key"}), 400
    
    batch = payload["batch"]
    try:
        raw = np.array(batch, dtype=float)
        if raw.ndim != 2 or raw.shape[1] != FEATURE_DIM:
            raise ValueError(f"Batch must be Nx{FEATURE_DIM}")
    except Exception as exc:
        logger.error(f"Batch inference failed: {exc}")
        return jsonify({"error": str(exc)}), 422

    # Scale columns 28 (Amount) and 29 (Time)
    amount_time = raw[:, [28, 29]]
    scaled_at = SCALER.transform(amount_time)

    # Reconstruct Nx30 matrix
    processed = np.hstack([raw[:, :28], scaled_at])

    # Vectorized bulk prediction (extremely fast)
    probas = MODEL.predict_proba(processed)[:, 1]
    is_fraud_arr = probas >= 0.5

    return jsonify({
        "fraud_probabilities": np.round(probas, 6).tolist(),
        "is_fraud": is_fraud_arr.tolist()
    })


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=PORT, debug=False)
