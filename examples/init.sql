CREATE TABLE `sources` (`id` integer,
`created_at` datetime,`updated_at` datetime,`deleted_at` datetime,
`rule_id` integer,
`data_source` integer,
`type` integer,
`value` text,PRIMARY KEY (`id`));

CREATE INDEX `idx_sources_deleted_at` ON `sources`(`deleted_at`);
CREATE TABLE `destinations` (`id` integer,`created_at` datetime,`updated_at` datetime,`deleted_at` datetime,`rule_id` integer,`data_source` integer,`type` integer,`value` text,PRIMARY KEY (`id`));
CREATE INDEX `idx_destinations_deleted_at` ON `destinations`(`deleted_at`);
CREATE TABLE `rules` (`id` integer,`created_at` datetime,`updated_at` datetime,`deleted_at` datetime,`trafik_kind` integer,`target` text,`prot` text,`opt` integer,`go_to` numeric,PRIMARY KEY (`id`));
CREATE INDEX `idx_rules_deleted_at` ON `rules`(`deleted_at`);
CREATE TABLE `matchers` (`id` integer,`created_at` datetime,`updated_at` datetime,`deleted_at` datetime,`rule_id` integer,`name` text,`key` text,`values` text,PRIMARY KEY (`id`),CONSTRAINT `fk_rules_matchers` FOREIGN KEY (`rule_id`) REFERENCES `rules`(`id`));
CREATE INDEX `idx_matchers_deleted_at` ON `matchers`(`deleted_at`);

CREATE TABLE `yaf_groups` (`id` integer,`created_at` datetime,
`updated_at` datetime,`deleted_at` datetime,`name` text,PRIMARY KEY (`id`));
CREATE UNIQUE INDEX `idx_name` ON `yaf_groups`(`name`);

CREATE INDEX `idx_yaf_groups_deleted_at` ON `yaf_groups`(`deleted_at`);
CREATE TABLE `yaf_resources` (`id` integer,`created_at` datetime,`updated_at` datetime,`deleted_at` datetime,`type` integer,`name` text,`yaf_group_id` integer,PRIMARY KEY (`id`),CONSTRAINT `fk_yaf_groups_entities` FOREIGN KEY (`yaf_group_id`) REFERENCES `yaf_groups`(`id`));