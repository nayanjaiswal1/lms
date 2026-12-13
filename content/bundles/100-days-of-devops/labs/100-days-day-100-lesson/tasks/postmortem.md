Copy `postmortem-template.md` to `postmortem.md` and fill it in from the evidence in the logs. The check parses it:

- all eight sections are present and have real content;
- `Impact` has `Failed requests: N` (the number of 5xx responses in `logs/app.log`, within 2), `Started: HH:MM:SS` (the first failed request) and `Mitigated: HH:MM:SS` (the last failed request), UTC;
- `Timeline` has at least 3 lines `- HH:MM:SS text` in time order, including the Started and Mitigated times and a mention of the deploy of the release that caused it;
- `Root cause` names the release that caused it and the mechanism;
- `Action items` has at least 3 lines, each with `owner:` and `due:`, and at least one that prevents a repeat (a test, canary, alert or check);
- it is **blameless**: no names to blame, no words like careless or lazy.
