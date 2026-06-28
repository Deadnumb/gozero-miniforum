CREATE TABLE `profile` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` bigint NOT NULL,
  `bio` varchar(500) NOT NULL DEFAULT '' COMMENT '个人简介',
  `location` varchar(128) NOT NULL DEFAULT '' COMMENT '所在地',
  `website` varchar(256) NOT NULL DEFAULT '' COMMENT '个人网站',
  `birthday` date DEFAULT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='个人资料表';