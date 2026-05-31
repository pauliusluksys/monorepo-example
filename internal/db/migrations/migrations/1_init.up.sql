CREATE TABLE IF NOT EXISTS `users` (
    `user_uuid`         UUID         NOT NULL PRIMARY KEY,
    `name`              VARCHAR(255) NOT NULL,
    `email`             VARCHAR(255) NOT NULL UNIQUE,
    `created_at`        timestamp    NOT NULL DEFAULT CURRENT_TIMESTAMP(),
) DEFAULT CHARSET = utf8mb3 COMMENT ='Holds information about the user';
