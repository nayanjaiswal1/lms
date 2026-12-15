-- Per-course country allow/block lists (#298). No rows = open course.
CREATE TABLE course_geo_rules (
    course_id    uuid    NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    country_code char(2) NOT NULL CHECK (country_code ~ '^[A-Z]{2}$'),
    kind         text    NOT NULL CHECK (kind IN ('allow', 'block')),
    PRIMARY KEY (course_id, country_code)
);
