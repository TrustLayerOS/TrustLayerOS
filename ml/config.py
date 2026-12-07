LEGACY_HEURISTIC_PATHS = frozenset(
    {"/ml/fraud", "/ml/bot", "/ml/anomaly", "/ml/evaluate"}
)


def validate_internal_token(environment: str, token: str) -> None:
    if environment.strip().lower() == "production" and not token.strip():
        raise RuntimeError("TRUSTLAYER_ML_TOKEN is required in production")


def legacy_heuristics_enabled(value: str) -> bool:
    return value.strip().lower() in {"1", "true", "yes"}


def legacy_heuristic_path_allowed(path: str, enabled: bool) -> bool:
    return enabled or path not in LEGACY_HEURISTIC_PATHS
