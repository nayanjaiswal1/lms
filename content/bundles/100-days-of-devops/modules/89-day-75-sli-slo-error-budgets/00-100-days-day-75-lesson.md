---
kind: lesson
stable_key: 100-days/day-75/lesson
course: 100-days-of-devops
section: day-75-sli-slo-error-budgets
section_title: 'Day 75: SLI, SLO and error budgets'
section_position: 89
section_group: 'Block 7: Observability (days 66 to 75)'
title: 'Day 75: Measure the SLI, spend the budget, alert on the burn'
estimated_minutes: 55
source:
  - original
---

Alerts on causes ("CPU above 80 percent") wake people for things users never notice. A service level objective starts from the users: how often should requests succeed, over what period? From that comes an error budget, the amount of failure you are allowed, and from the budget comes an alert that fires when it is being spent too fast.

## SLI, SLO, error budget

A **service level indicator (SLI)** is a measurement of user experience, a ratio of good events to valid events: requests that succeeded divided by all requests; or requests faster than 300 ms divided by all. A **service level objective (SLO)** is the target for that ratio over a window, for example 99.9 percent of requests succeed over 30 days. The **error budget** is the rest: 0.1 percent, which for a 30 day window is 43.2 minutes of total outage. The budget exists to be spent on releases and experiments; when it is gone, reliability work takes priority over features.

Computing an SLI from counters is a ratio of rates over a window: `sum(rate(good[1h])) / sum(rate(total[1h]))`. Use the same window on both sides and aggregate both to the same labels.

[[lab-task:1]]

## Budget arithmetic and burn rate

Everything else follows from three formulas. Budget = `(100 - SLO)` percent of the window. **Burn rate** = observed error ratio divided by the allowed error ratio; 1 means you exhaust exactly the whole budget at the end of the window, 10 means you will exhaust it in a tenth of the window. Remaining budget = `(SLI - SLO) / (100 - SLO)`.

[[lab-task:2]]

## Multi-window burn-rate alerts

Paging on the SLI itself is too slow and too noisy. The practical recipe is to alert on burn rate with two windows joined by `and`. The long window proves the problem is big (a 14.4x burn over one hour has eaten 2 percent of a 30 day budget); the short window, about a twelfth of the long one, proves it is still happening, so the page clears soon after the fix instead of lingering for an hour. A short blip trips only the short window and does not page.

```yaml
- alert: ErrorBudgetBurn
  expr: |
    (sum(rate(http_requests_total{code=~"5.."}[1h])) / sum(rate(http_requests_total[1h])) > 14.4 * 0.001)
    and
    (sum(rate(http_requests_total{code=~"5.."}[5m])) / sum(rate(http_requests_total[5m])) > 14.4 * 0.001)
  for: 2m
  labels: {severity: page}
```

`promtool test rules` replays synthetic series, so you can prove an alert fires for an outage and stays quiet for a spike without waiting for either to happen.

[[lab-task:3]]

## A second, slower alert

A second pair of windows catches the leak that never pages: 6x over 6 hours with a 30 minute short window, routed to a ticket queue instead of a pager. Together the two alerts cover fast and slow spending of the same budget with very little noise.

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d75-q1", "type": "mcq",
    "prompt": "A service has a 99.95 percent SLO over 30 days and its observed error ratio over the last hour is 0.5 percent. What is the burn rate?",
    "options": [
      {"id": "a", "text": "10, because 0.5 percent divided by the allowed 0.05 percent is 10"},
      {"id": "b", "text": "0.5"},
      {"id": "c", "text": "99.5"},
      {"id": "d", "text": "1, because any error counts the same"}
    ],
    "correct": "a",
    "explanation": "Burn rate is observed error ratio over allowed error ratio: 0.005 / 0.0005 = 10, so the budget would be gone in a tenth of the window." },
  { "id": "d75-q2", "type": "mcq",
    "prompt": "Why does a burn-rate page require both a long and a short window?",
    "options": [
      {"id": "a", "text": "The long window shows the problem is large; the short one shows it is still happening, so the alert resolves soon after the fix"},
      {"id": "b", "text": "Prometheus cannot evaluate a single window"},
      {"id": "c", "text": "Two windows halve the evaluation cost"},
      {"id": "d", "text": "The short window is only used for the dashboard"}
    ],
    "correct": "a",
    "explanation": "With the long window alone the alert keeps firing long after recovery; with the short window alone every spike pages." }
] }
```
