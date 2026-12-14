WITH labelled AS (
    SELECT user_id,
           meta->>'category' AS label,
           regexp_replace(lower(meta->>'category'), '[^[:alnum:]]+', '', 'g') AS k,
           count(*) AS n
      FROM learning_annotations
     WHERE annotation_type = 'mistake' AND COALESCE(meta->>'category', '') <> ''
     GROUP BY user_id, meta->>'category'
), winner AS (
    SELECT DISTINCT ON (user_id, k) user_id, k, label
      FROM labelled
     WHERE k <> ''
     ORDER BY user_id, k, n DESC, length(label), label
)
UPDATE learning_annotations la
   SET meta = jsonb_set(la.meta, '{category}', to_jsonb(w.label))
  FROM winner w
 WHERE la.annotation_type = 'mistake'
   AND la.user_id = w.user_id
   AND regexp_replace(lower(la.meta->>'category'), '[^[:alnum:]]+', '', 'g') = w.k
   AND la.meta->>'category' <> w.label;
