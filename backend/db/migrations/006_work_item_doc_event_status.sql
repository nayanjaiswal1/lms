-- Doc events now record the doc status they moved to in to_value (the dashboard's doc turnaround and
-- review rounds read it). Backfill earlier events from the fixed reason each code path wrote.
UPDATE work_item_events SET to_value = CASE reason
        WHEN 'submitted for review' THEN 'in_review'
        WHEN 'spec changed after approval' THEN 'in_review'
        WHEN 'requirement changed' THEN 'in_review'
        WHEN 'changes requested' THEN 'changes_requested'
        WHEN 'approved' THEN 'approved'
    END
 WHERE kind = 'doc' AND to_value IS NULL
   AND reason IN ('submitted for review', 'spec changed after approval', 'requirement changed', 'changes requested', 'approved');
