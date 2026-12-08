import pytest

from config import (
    legacy_heuristic_path_allowed,
    legacy_heuristics_enabled,
    validate_internal_token,
    validate_legacy_heuristics,
)


def test_production_requires_internal_token():
    with pytest.raises(RuntimeError, match="TRUSTLAYER_ML_TOKEN is required"):
        validate_internal_token("production", "")


def test_production_accepts_internal_token():
    validate_internal_token("production", "production-ml-token-value-at-least-32-chars")


def test_production_rejects_weak_internal_token():
    with pytest.raises(RuntimeError, match="at least 32 characters"):
        validate_internal_token("production", "short-token")


def test_production_rejects_placeholder_internal_token():
    with pytest.raises(RuntimeError, match="development placeholder"):
        validate_internal_token("production", "changeme-ml-token-value-at-least-32-chars")


def test_development_can_omit_internal_token():
    validate_internal_token("development", "")


def test_legacy_heuristics_are_opt_in():
    assert legacy_heuristics_enabled("true") is True
    assert legacy_heuristics_enabled("1") is True
    assert legacy_heuristics_enabled("") is False
    assert legacy_heuristics_enabled("false") is False


def test_legacy_heuristic_routes_are_blocked_unless_opted_in():
    for path in ("/ml/fraud", "/ml/bot", "/ml/anomaly", "/ml/evaluate"):
        assert legacy_heuristic_path_allowed(path, False) is False
        assert legacy_heuristic_path_allowed(path, True) is True
    assert legacy_heuristic_path_allowed("/ml/voice", False) is True


def test_production_rejects_legacy_heuristic_enablement():
    with pytest.raises(RuntimeError, match="TRUSTLAYER_ENABLE_LEGACY_HEURISTICS"):
        validate_legacy_heuristics("production", True)


def test_nonproduction_allows_explicit_legacy_heuristic_opt_in():
    validate_legacy_heuristics("staging", True)
    validate_legacy_heuristics("production", False)
