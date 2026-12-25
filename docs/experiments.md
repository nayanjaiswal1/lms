# Experiments

An experiment is defined in code (`definitions` in `backend/internal/experiments/service.go`) next to the page that reads it, so none can exist that nothing uses. A super admin starts and stops it under Platform > Experiments; both are audited.

- The version is `feature_rollout_bucket(user, 'exp:' + key)` split evenly, so it never changes for a person and differs between experiments.
- `experiment_exposures` gets one row per person, the first time they see it. Before the start and after a stop everybody gets `control`.
- A conversion is any course enrolment between the first exposure and the stop.

To add one: add a definition, call `getVariant(key)` in a server component, and render the versions.

Percentage rollout of features is separate: see `rollout_pct` under Platform > Feature groups.

`ponytail:` even splits and one goal. Add weights or goals when an experiment needs them.
