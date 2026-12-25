# backend/internal/realtime

Design notes keyed by file and declaration.
Update the entry when you change the code it describes.

## hub.go

See docs/live-and-cohort-features.md. push drops an event when a tab's buffer is full: events only say "refetch", so a later one does the same job.
