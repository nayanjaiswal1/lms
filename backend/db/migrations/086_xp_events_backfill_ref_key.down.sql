UPDATE xp_events SET ref_key = NULL WHERE reason IN ('module_completed', 'course_completed');
