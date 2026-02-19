CREATE TABLE IF NOT EXISTS `users` (
    `id` bigint unsigned AUTO_INCREMENT PRIMARY KEY,
    `name` varchar(255) DEFAULT NULL,
    `email` varchar(255) NOT NULL,
    `phone_number` varchar(20) DEFAULT NULL,
    `password` varchar(255) NOT NULL,
    `is_verified` boolean DEFAULT false,
    `role` varchar(20) DEFAULT 'user',
    `created_at` datetime(3) DEFAULT NULL,
    `updated_at` datetime(3) DEFAULT NULL,
    `deleted_at` datetime(3) DEFAULT NULL,
    UNIQUE KEY `idx_users_email` (`email`),
    KEY `idx_users_phone_number` (`phone_number`),
    KEY `idx_users_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `userDetails` (
    `id` bigint unsigned AUTO_INCREMENT PRIMARY KEY,
    `address` varchar(255) DEFAULT NULL,
    `city` varchar(100) DEFAULT NULL,
    `road` varchar(100) DEFAULT NULL,
    `user_id` bigint unsigned NOT NULL,
    `created_at` datetime(3) DEFAULT NULL,
    `updated_at` datetime(3) DEFAULT NULL,
    UNIQUE KEY `idx_userDetails_user_id` (`user_id`),
    CONSTRAINT `fk_userDetails_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `images` (
    `id` bigint unsigned AUTO_INCREMENT PRIMARY KEY,
    `disk_type` varchar(20) DEFAULT NULL,
    `path` varchar(255) NOT NULL,
    `original_name` varchar(255) NOT NULL,
    `modified_name` varchar(255) NOT NULL,
    `created_at` datetime(3) DEFAULT NULL,
    `updated_at` datetime(3) DEFAULT NULL,
    `user_detail_id` bigint unsigned DEFAULT NULL,
    UNIQUE KEY `idx_images_user_detail_id` (`user_detail_id`),
    CONSTRAINT `fk_images_user_detail` FOREIGN KEY (`user_detail_id`) REFERENCES `userDetails` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `refreshTokens` (
    `id` bigint unsigned AUTO_INCREMENT PRIMARY KEY,
    `token` text NOT NULL,
    `user_id` bigint unsigned NOT NULL,
    `created_at` datetime(3) DEFAULT NULL,
    `expires_at` datetime(3) DEFAULT NULL,
    KEY `idx_refreshTokens_user_id` (`user_id`),
    CONSTRAINT `fk_refreshTokens_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `social_profiles` (
    `id` bigint unsigned AUTO_INCREMENT PRIMARY KEY,
    `user_id` bigint unsigned NOT NULL,
    `provider` varchar(255) NOT NULL,
    `provider_id` varchar(255) NOT NULL,
    `name` varchar(255) DEFAULT NULL,
    `photo_url` varchar(2048) DEFAULT NULL,
    `created_at` datetime(3) DEFAULT NULL,
    `updated_at` datetime(3) DEFAULT NULL,
    `deleted_at` datetime(3) DEFAULT NULL,
    UNIQUE KEY `idx_user_provider` (`user_id`, `provider`),
    KEY `idx_social_profiles_deleted_at` (`deleted_at`),
    CONSTRAINT `fk_social_profiles_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
