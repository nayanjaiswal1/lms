UPDATE user_profiles SET learning_goal = CASE learning_goal
    WHEN 'get_promotion'  THEN 'become_senior'
    WHEN 'switch_careers' THEN 'switch_company'
    WHEN 'build_project'  THEN 'learn_technology'
    WHEN 'stay_current'   THEN 'learn_technology'
    WHEN 'compliance'     THEN 'upskill_team'
END
WHERE learning_goal IN ('get_promotion', 'switch_careers', 'build_project', 'stay_current', 'compliance');
