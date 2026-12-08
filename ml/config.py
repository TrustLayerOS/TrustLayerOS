LEGACY_HEURISTIC_PATHS = frozenset(
    {"/ml/fraud", "/ml/bot", "/ml/anomaly", "/ml/evaluate"}
)


def validate_internal_token(environment: str, token: str) -> None:
    if environment.strip().lower() != "production":
        return
    value = token.strip()
    if not value:
        raise RuntimeError("TRUSTLAYER_ML_TOKEN is required in production")
    lower = value.lower()
    if "changeme" in lower or lower.startswith("dev-") or "for-development" in lower:
        raise RuntimeError("TRUSTLAYER_ML_TOKEN looks like a development placeholder")
    if len(value) < 32:
        raise RuntimeError("TRUSTLAYER_ML_TOKEN must be at least 32 characters")


def legacy_heuristics_enabled(value: str) -> bool:
    return value.strip().lower() in {"1", "true", "yes"}


def validate_legacy_heuristics(environment: str, enabled: bool) -> None:
    if environment.strip().lower() == "production" and enabled:
        raise RuntimeError("TRUSTLAYER_ENABLE_LEGACY_HEURISTICS is not allowed in production")


def legacy_heuristic_path_allowed(path: str, enabled: bool) -> bool:
    return enabled or path not in LEGACY_HEURISTIC_PATHS
