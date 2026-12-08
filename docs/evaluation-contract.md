# Evaluation response contract

The public evaluation response is versioned by the `/v1` API path. `POST
/v1/evaluate` and `POST /v1/sessions/{id}/complete` return the same
`EvaluationResult` shape. Breaking changes require a new API version and
coordinated SDK support.

## Fields

| Field | Shape | Contract |
|---|---|---|
| `session_id` | string | Evaluated session identifier. |
| `human_probability` | number | Session signal output; the name does not guarantee statistical calibration or prove personhood. |
| `deepfake_risk` | number | Media-risk output; interpretation depends on the available media signals and model implementation. |
| `integrity_score` | number | Interview-integrity rule output. |
| `recommendation` | enum | `allow`, `monitor`, `verify`, `review`, `restrict`, or `block`. Treat as a customer-policy recommendation, not an identity decision. |
| `reasons` | string array | Short decision factors; can be empty. |
| `confidence` | number | Internal confidence indicator; not a calibrated probability or comparable across modules without validation. |
| `trust_score` | object | `trust_score`, `confidence`, `status`, `reasons`, and optional component scores. The score is on a 0–100 scale. |
| `risk_score` | object | `risk_score`, `level`, `confidence`, `factors`, `primary_factors`, and optional dimensions. The score is on a 0–100 scale. |
| `explanation` | string array | Human-readable factors contributing to the evaluation. |
| `policy_actions` | optional string array | Actions produced by the configured policy. |
| `modules` | object | Per-module results; individual modules are omitted when not returned. |
| `field_provenance` | optional object array | Entries contain `field`, `source`, and `note`. Source labels describe implementation, not evidence coverage. |
| `shadow_scores` | optional object | Diagnostic results for shadow model versions; never drives the recommendation. |
| `created_at` | timestamp | Evaluation creation time in UTC. |

`field_provenance.source` is an extensible string. Current implementations
include `calibrated_map`, `calibrated_tabular`, `blend`, `heuristic`,
`heuristic_fallback`, `mixed`, `onnx`, and `rule`. Do not hard-code that list
as exhaustive.

## Missing signals and decision use

The current response has no generic `missing_signals` or signal-coverage
field. Numeric outputs may still be present when inputs are incomplete;
`0` is a score, not a declaration that a sensor was available or that the
session is safe. Module objects and reasons provide context, but neither
`field_provenance` nor `confidence` is a calibrated measure of data coverage.
Customers must define their own abstention, review, and fallback policy and
validate thresholds against consented, representative data before using
recommendations for consequential decisions.

The TypeScript and Python SDK response models mirror this contract. The
Python model keeps compatibility defaults for omitted numeric values; those
defaults are not server evidence and must not be interpreted as measured
scores.
