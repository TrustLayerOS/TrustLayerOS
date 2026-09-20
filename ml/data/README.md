# Private labeled media (git-lfs / bucket)

Do not commit raw webcam / voice clips here. Use `ml/eval/fixtures/` for synthetic
sessions that CI runs against. When you have ≥50 real clips per class, convert them
to fixture JSON and re-run `train_tabular.py` + `run_eval.py`.
