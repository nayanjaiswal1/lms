-- Icons and durations for the paths and courses the other fixtures just seeded (functions from migrations 028, 030, 031).
SELECT apply_path_icons();
-- Seeds may still carry a hand-written duration in a title (migration 030 moves it into duration_days).
SELECT apply_path_durations();
SELECT apply_course_durations();
