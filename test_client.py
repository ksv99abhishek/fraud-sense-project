"""
fraud-sense/test_client.py
───────────────────────────
Integration test script: sends 5 varied POST /verify requests to the
Go API and pretty-prints the responses.

Usage:
    python test_client.py [--host http://localhost:8080]

Requires: requests  (pip install requests)
"""

import argparse
import json
import sys
import time
from datetime import datetime

try:
    import requests
except ImportError:
    print("[ERROR] 'requests' package not found. Run: pip install requests")
    sys.exit(1)

# ── Test transaction samples ──────────────────────────────────────────────────
# Each sample contains the fields accepted by POST /verify.
# 'features' (V1-V28 PCA components) are omitted for most cases; the Go API
# will zero-pad them, letting the model classify based on Amount/Time alone.
SAMPLES = [
    {
        "transaction_id": "TXN-001-LEGIT",
        "amount": 12.50,
        "merchant": "Starbucks Coffee",
        "card_last4": "4242",
        # Small, everyday transaction -> Legitimate
    },
    {
        "transaction_id": "TXN-002-LEGIT",
        "amount": 89.99,
        "merchant": "Amazon Prime",
        "card_last4": "1234",
        # Mid-range e-commerce -> Legitimate
    },
    {
        "transaction_id": "TXN-003-DEMO-FRAUD",
        "amount": 2999.00,
        "merchant": "Suspect Wallet Transfer",
        "card_last4": "0000",
        # Push V14 and V17 to extreme negative values (-15 is standard for fraud)
        "features": [
            -3.04, 1.12, 2.34, -1.09, 0.75, -1.05, 0.33, -0.22,
            -0.57, 0.09, -0.81, 0.45, -0.22, -15.14, 0.31, 0.05,
            -18.75, 0.35, 0.11, 0.23, -0.64, 0.01, 0.42, -0.28,
            0.08, -0.15, 0.06, -0.02, 
        ]
    },
    {
        "transaction_id": "TXN-004-EXTREME-FRAUD",
        "amount": 10500.00,
        "merchant": "Global Wire Transit",
        "card_last4": "9999",
        # Extreme across many PCA components
        "features": [
            -15.77, 10.48, -12.91, 10.20, -10.08, 6.64, -12.70, 5.11,
            -8.34, 4.54, -7.15, 5.71, -5.43, -20.21, 4.92, 0.17,
            -22.42, 4.90, 3.30, 1.52, -4.92, 0.03, 3.67, -3.54,
            0.15, -0.38, 0.12, -0.09,
        ]
    },
    {
        "transaction_id": "TXN-005-LEGIT",
        "amount": 245.00,
        "merchant": "Best Buy Electronics",
        "card_last4": "5678",
        # Normal retail purchase -> Legitimate
    },
]

# ── ANSI colours (disabled on Windows if needed) ──────────────────────────────
GREEN  = "\033[92m"
RED    = "\033[91m"
YELLOW = "\033[93m"
CYAN   = "\033[96m"
RESET  = "\033[0m"
BOLD   = "\033[1m"


def colour(text: str, code: str) -> str:
    return f"{code}{text}{RESET}"


def run_tests(host: str) -> None:
    url = f"{host}/verify"
    print(colour(f"\n{'='*60}", CYAN))
    print(colour(f"  Fraud-Sense Integration Test  —  {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}", BOLD))
    print(colour(f"  Target: {url}", CYAN))
    print(colour(f"{'='*60}\n", CYAN))

    passed = failed = 0

    for i, sample in enumerate(SAMPLES, start=1):
        print(colour(f"[{i}/5] {sample['transaction_id']}", BOLD), end=" … ")
        sys.stdout.flush()

        t0 = time.perf_counter()
        try:
            resp = requests.post(url, json=sample, timeout=15)
            latency = (time.perf_counter() - t0) * 1000
            data = resp.json()
        except requests.exceptions.ConnectionError:
            print(colour("FAILED — Connection refused", RED))
            print(colour("        Is the API running? (`docker compose up` or `go run api/main.go`)", YELLOW))
            failed += 1
            continue
        except Exception as exc:
            print(colour(f"FAILED — {exc}", RED))
            failed += 1
            continue

        status = data.get("status", "unknown")
        score  = data.get("confidence_score", 0)

        status_col = RED if status == "Fraud" else GREEN
        print(colour(status, status_col),
              f"| score={colour(f'{score:.4f}', YELLOW)} | {latency:.0f}ms")

        print(f"    {json.dumps(data, indent=4)}\n")
        passed += 1

    print(colour(f"{'='*60}", CYAN))
    print(f"  Results: {colour(str(passed), GREEN)} passed / {colour(str(failed), RED)} failed  out of {len(SAMPLES)} tests")
    print(colour(f"{'='*60}\n", CYAN))

    if failed:
        sys.exit(1)


def main() -> None:
    parser = argparse.ArgumentParser(description="Fraud-Sense API integration test")
    parser.add_argument("--host", default="http://localhost:8080",
                        help="Base URL of the Go API (default: http://localhost:8080)")
    args = parser.parse_args()
    run_tests(args.host)


if __name__ == "__main__":
    main()
