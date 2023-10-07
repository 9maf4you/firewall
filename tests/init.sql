PRAGMA foreign_keys=OFF;
BEGIN TRANSACTION;


CREATE TABLE IF NOT EXISTS "matchers" (`id` integer,`created_at` datetime,`updated_at` datetime,`deleted_at` datetime,`rule_id` integer,`name` text,`key` text,`values` text,PRIMARY KEY (`id`),CONSTRAINT `fk_rules_matchers` FOREIGN KEY (`rule_id`) REFERENCES `rules`(`id`));
CREATE TABLE `sources` (`id` integer,`created_at` datetime,`updated_at` datetime,`deleted_at` datetime,`rule_id` integer,`data_source` integer,`type` integer,`value` text,PRIMARY KEY (`id`));
/*
INSERT INTO sources VALUES(1,'2023-09-21 22:49:40.322015544+02:00','2023-09-21 22:49:40.322015544+02:00',NULL,1,1,1,'src1');
INSERT INTO sources VALUES(2,'2023-09-21 22:59:39.166267246+02:00','2023-09-21 22:59:39.166267246+02:00',NULL,2,2,2,'src2');
INSERT INTO sources VALUES(3,'2023-09-22 00:06:40.503477225+02:00','2023-09-22 00:06:40.503477225+02:00',NULL,3,2,2,'src1');
INSERT INTO sources VALUES(4,'2023-09-22 00:06:40.503477225+02:00','2023-09-22 00:06:40.503477225+02:00',NULL,3,2,2,'src3');
*/

CREATE TABLE `destinations` (`id` integer,`created_at` datetime,`updated_at` datetime,`deleted_at` datetime,`rule_id` integer,`data_source` integer,`type` integer,`value` text,PRIMARY KEY (`id`));
/*
INSERT INTO destinations VALUES(1,'2023-09-21 22:49:40.323859819+02:00','2023-09-21 22:49:40.323859819+02:00',NULL,1,1,1,'dst1');
INSERT INTO destinations VALUES(2,'2023-09-21 22:59:39.167927723+02:00','2023-09-21 22:59:39.167927723+02:00',NULL,2,1,1,'dst1');
INSERT INTO destinations VALUES(3,'2023-09-22 00:06:40.506978204+02:00','2023-09-22 00:06:40.506978204+02:00',NULL,3,1,1,'dst3');
*/

CREATE TABLE `rules` (`id` integer,`created_at` datetime,`updated_at` datetime,`deleted_at` datetime,`target` text,`prot` text,`opt` integer,`go_to` numeric, `trafik_kind` integer,PRIMARY KEY (`id`));
/*
INSERT INTO rules VALUES(1,'2023-09-21 22:49:40.31600463+02:00','2023-09-21 22:49:40.31600463+02:00',NULL,'DROP','tcp',0,0,NULL);
INSERT INTO rules VALUES(2,'2023-09-21 22:59:39.160420342+02:00','2023-09-21 22:59:39.160420342+02:00',NULL,'ACCEPT','tcp',0,0,NULL);
INSERT INTO rules VALUES(3,'2023-09-22 00:06:40.494862678+02:00','2023-09-22 00:06:40.494862678+02:00',NULL,'ACCEPT','tcp',0,0,NULL);
*/

CREATE TABLE `agents` (`id` integer,`created_at` datetime,`updated_at` datetime,`deleted_at` datetime,`hostname` text,`addr` text,`os` text,`version` text,`approved` numeric,PRIMARY KEY (`id`));


CREATE TABLE `casbin_rule` (`id` integer,`ptype` text,`v0` text,`v1` text,`v2` text,`v3` text,`v4` text,`v5` text,PRIMARY KEY (`id`));
/*
INSERT INTO casbin_rule VALUES(1,'p','usergroup1','dst1','read','','','');
INSERT INTO casbin_rule VALUES(2,'g2','dst1','resourcegroup1','','','','');
INSERT INTO casbin_rule VALUES(3,'g','user1','usergroup1','','','','');
*/

CREATE INDEX `idx_matchers_deleted_at` ON `matchers`(`deleted_at`);
CREATE INDEX `idx_sources_deleted_at` ON `sources`(`deleted_at`);
CREATE INDEX `idx_destinations_deleted_at` ON `destinations`(`deleted_at`);
CREATE INDEX `idx_rules_deleted_at` ON `rules`(`deleted_at`);
CREATE INDEX `idx_agents_deleted_at` ON `agents`(`deleted_at`);
CREATE UNIQUE INDEX idx_casbin_rule ON casbin_rule (ptype,v0,v1,v2,v3,v4,v5);

COMMIT;
