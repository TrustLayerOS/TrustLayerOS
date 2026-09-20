# Labeled eval data (Track A / M1)

Synthetic session fixtures live in `ml/eval/fixtures/` (generated, committed for CI).

## Classes (≥50 each)

| Class | Label intent |
|---|---|
| `live_human` | Webcam-like live pass |
| `screen_replay` | Phone / screen replay |
| `voice_clone` | High clone probability audio |
| `empty_bot` | No behavior / automation |
| `window_switch` | AI-assisted interview burst |
| `fraud_burst` | Device / login / network fraud cues |

## Real clips (private)

Store private AV under `ml/data/` (git-lfs or private bucket) — **do not commit PII**.
Convert to the same JSON schema (`id`, `class`, `labels`, `events`) before eval.

```bash
cd ml/eval
python generate_fixtures.py
python train_tabular.py
python run_eval.py --ci
python check_drift.py
```

Hold-out is the last 20% per class. Never tune thresholds on the hold-out report.
CI runs `run_eval.py --ci` + `check_drift.py` on every PR.
