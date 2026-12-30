DELETE FROM `project_user`
WHERE NOT EXISTS (
    SELECT 1
    FROM `project` p
    JOIN `namespace_user` nu
        ON nu.`namespace_id` = p.`namespace_id`
       AND nu.`user_id` = `project_user`.`user_id`
    WHERE p.`id` = `project_user`.`project_id`
);
