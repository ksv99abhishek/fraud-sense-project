"""
fraud-sense/ml/train_model.py
─────────────────────────────
Trains a Random Forest classifier on the Kaggle Credit Card Fraud dataset.

Steps:
  1. Load creditcard.csv
  2. Scale Amount & Time with StandardScaler
  3. Apply SMOTE to balance classes
  4. Train RandomForestClassifier
  5. Persist fraud_model.pkl + scaler.pkl
  6. Write metrics_report.txt (confusion matrix + F1-score)

Run from the project root:
    python ml/train_model.py
"""

import os
import sys
import time

import joblib
import numpy as np
import pandas as pd
from imblearn.over_sampling import SMOTE
from sklearn.ensemble import RandomForestClassifier
from sklearn.metrics import (
    classification_report,
    confusion_matrix,
    f1_score,
)
from sklearn.model_selection import train_test_split
from sklearn.preprocessing import StandardScaler

# ── Paths ────────────────────────────────────────────────────────────────────
SCRIPT_DIR = os.path.dirname(os.path.abspath(__file__))
CSV_PATH   = os.path.join(SCRIPT_DIR, "creditcard.csv")
MODEL_PATH = os.path.join(SCRIPT_DIR, "fraud_model.pkl")
SCALER_PATH = os.path.join(SCRIPT_DIR, "scaler.pkl")
REPORT_PATH = os.path.join(SCRIPT_DIR, "metrics_report.txt")


def load_data(csv_path: str) -> pd.DataFrame:
    print(f"[+] Loading dataset from {csv_path} …")
    df = pd.read_csv(csv_path)
    print(f"    Rows: {len(df):,}  |  Frauds: {df['Class'].sum():,}  "
          f"({df['Class'].mean()*100:.3f}%)")
    return df


def preprocess(df: pd.DataFrame):
    """Scale Amount & Time; return feature matrix X and label vector y."""
    scaler = StandardScaler()
    df = df.copy()
    df[["scaled_Amount", "scaled_Time"]] = scaler.fit_transform(
        df[["Amount", "Time"]]
    )
    df.drop(columns=["Amount", "Time"], inplace=True)

    # Move Class to the last column for clarity
    feature_cols = [c for c in df.columns if c != "Class"]
    X = df[feature_cols].values
    y = df["Class"].values
    return X, y, scaler


def apply_smote(X_train, y_train):
    print("[+] Applying SMOTE to balance class distribution …")
    smote = SMOTE(random_state=42)
    X_res, y_res = smote.fit_resample(X_train, y_train)
    unique, counts = np.unique(y_res, return_counts=True)
    for cls, cnt in zip(unique, counts):
        label = "Fraud" if cls == 1 else "Legitimate"
        print(f"    {label}: {cnt:,}")
    return X_res, y_res


def train(X_train, y_train) -> RandomForestClassifier:
    print("[+] Training Random Forest Classifier …")
    t0 = time.time()
    clf = RandomForestClassifier(
        n_estimators=100,
        max_depth=None,
        random_state=42,
        n_jobs=-1,
        class_weight="balanced",
    )
    clf.fit(X_train, y_train)
    elapsed = time.time() - t0
    print(f"    Training complete in {elapsed:.1f}s")
    return clf


def evaluate(clf, X_test, y_test, report_path: str):
    print("[+] Evaluating model on test set …")
    y_pred = clf.predict(X_test)

    cm = confusion_matrix(y_test, y_pred)
    f1 = f1_score(y_test, y_pred)
    report = classification_report(y_test, y_pred,
                                   target_names=["Legitimate", "Fraud"])

    lines = [
        "=" * 60,
        "  FRAUD-SENSE -- Model Metrics Report",
        f"  Generated: {time.strftime('%Y-%m-%d %H:%M:%S')}",
        "=" * 60,
        "",
        "Confusion Matrix",
        "-" * 16,
        "                  Predicted",
        "                  Legitimate  Fraud",
        f"Actual  Legitimate  {cm[0][0]:>10,}  {cm[0][1]:>5,}",
        f"        Fraud       {cm[1][0]:>10,}  {cm[1][1]:>5,}",
        "",
        "Classification Report",
        "-" * 21,
        report,
        "",
        f"Weighted F1-Score : {f1:.6f}",
        "=" * 60,
    ]
    text = "\n".join(lines)
    print(text)

    with open(report_path, "w", encoding="utf-8") as fh:
        fh.write(text)
    print(f"[+] Metrics saved -> {report_path}")


def main():
    if not os.path.exists(CSV_PATH):
        print(f"[ERROR] Dataset not found: {CSV_PATH}", file=sys.stderr)
        sys.exit(1)

    df = load_data(CSV_PATH)
    X, y, scaler = preprocess(df)

    X_train, X_test, y_train, y_test = train_test_split(
        X, y, test_size=0.2, random_state=42, stratify=y
    )

    X_train_res, y_train_res = apply_smote(X_train, y_train)
    clf = train(X_train_res, y_train_res)
    evaluate(clf, X_test, y_test, REPORT_PATH)

    joblib.dump(clf, MODEL_PATH)
    joblib.dump(scaler, SCALER_PATH)
    print(f"[+] Model  saved → {MODEL_PATH}")
    print(f"[+] Scaler saved → {SCALER_PATH}")
    print("\n✅  Training pipeline complete!")


if __name__ == "__main__":
    main()
