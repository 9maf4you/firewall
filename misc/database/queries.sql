/* 
### TODO
    1. create sequances to ID for every resource except many 2 many tables
        tags, rules, groups, resources, netgroups, netresources

### TODO 
*/
CREATE TABLE rules (
    id INT PRIMARY KEY,
    name TEXT,
    CONSTRAINT rule_name_uniq_const UNIQUE(name)
);

CREATE TABLE tags (
    id INT,
    name TEXT,
    CONSTRAINT tags_name_uniq_const UNIQUE(name),
    CONSTRAINT tags_pk PRIMARY KEY(id)
);


CREATE TABLE tags2src (
                          tags_id INT,
    rules_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (rules_id) REFERENCES rules(id),
    CONSTRAINT tags_fk FOREIGN KEY (tags_id) REFERENCES tags(id)
);


CREATE TABLE tags2dst (
    tags_id INT,
    rules_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (rules_id) REFERENCES rules(id),
    CONSTRAINT tags_fk FOREIGN KEY (tags_id) REFERENCES tags(id)
);

CREATE TABLE groups (
    id INT,
    name TEXT,
    CONSTRAINT group_name_uniq_const UNIQUE(name),
    CONSTRAINT group_pk PRIMARY KEY(id)
);



CREATE TABLE grp2src (
                         groups_id INT, -- NOT NULL
    rules_id INT, -- NOT NULL
    CONSTRAINT rules_fk FOREIGN KEY (rules_id) REFERENCES rules(id),
    CONSTRAINT groups_fk FOREIGN KEY (groups_id) REFERENCES groups(id)
);


CREATE TABLE grp2dst (
    groups_id INT,
    rules_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (rules_id) REFERENCES rules(id),
    CONSTRAINT groups_fk FOREIGN KEY (groups_id) REFERENCES groups(id)
);

/*CREATE SEQUENCE id_resources_seq;*/
CREATE TABLE resources (
    id INT PRIMARY KEY,
    name TEXT,
    group_id INT,
    tags_id INT,
    CONSTRAINT resources_name_uniq_const UNIQUE(name),
    CONSTRAINT resources_groups_fk 
        FOREIGN KEY (group_id) REFERENCES groups(id),
    CONSTRAINT resources_tags_fk 
        FOREIGN KEY (tags_id) REFERENCES tags(id)
);

CREATE TABLE res2src (
    resources_id INT,
    rules_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (rules_id) REFERENCES rules(id),
    CONSTRAINT resources_fk FOREIGN KEY (resources_id) REFERENCES resources(id)
);

CREATE TABLE res2dst (
    resources_id INT,
    rules_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (rules_id) REFERENCES rules(id),
    CONSTRAINT resources_fk FOREIGN KEY (resources_id) REFERENCES resources(id)
);




CREATE TABLE netgroups (
    id INT,
    name TEXT,
    CONSTRAINT netgroups_name_uniq_const UNIQUE(name),
    CONSTRAINT netgroups_pk PRIMARY KEY(id)
);

CREATE TABLE netgrp2src (
                            netgroups_id INT,
    rules_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (rules_id) REFERENCES rules(id),
    CONSTRAINT net_groups_fk FOREIGN KEY (netgroups_id) REFERENCES netgroups(id)
);


CREATE TABLE netgrp2dst (
    netgroups_id INT,
    rules_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (rules_id) REFERENCES rules(id),
    CONSTRAINT net_groups_fk FOREIGN KEY (netgroups_id) REFERENCES netgroups(id)
);


CREATE TABLE netresources (
    id INT PRIMARY KEY,
    name inet,
    netgroup_id INT,
    CONSTRAINT netresources_name_uniq_const UNIQUE(name),
    CONSTRAINT netresources_fk 
        FOREIGN KEY (netgroup_id) REFERENCES netgroups(id)
);

CREATE TABLE netres2src (
    netresources_id INT,
    rules_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (rules_id) REFERENCES rules(id),
    CONSTRAINT net_resources_fk FOREIGN KEY (netresources_id) REFERENCES netresources(id)
);

CREATE TABLE netres2dst (
                            netresources_id INT,
    rules_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (rules_id) REFERENCES rules(id),
    CONSTRAINT net_resources_fk FOREIGN KEY (netresources_id) REFERENCES netresources(id)
);








/* ### Network and Network groups ### */
/* 
    1. `netgroups` must be exist without releations
    2. `netresources` must be exist without releations
    3. `netresources` could be exist with relation to `netgroups`
    4. `netgroups` could be related to many `netresources`
    5. `netresources` must have just one `netgroups`
*/
BEGIN;
insert into netgroups (id, name) values(1, 'internal-networks');    /* 1, */

insert into netresources (id, name) values(1, '10.10.10.10/24');    /* 2, */
insert into netresources (id, name) values(2, '10.10.0.0/8');       /* 2, */
insert into netresources (id, name, netgroup_id) values(3, '10.10.10.10', 1);       /* 3, */
insert into netresources (id, name, netgroup_id) values(4, '140.82.121.4', 1);       /* 3,4 */
insert into netresources (id, name, netgroup_id) values(5, '140.82/8', 1);       /* 3,4 */
COMMIT;

insert into netgroups (id, name) values(2, 'cvs-networks');    /* 1, */
insert into netgrp2dst (netgroups_id, rules_id) values(2, 1);    /* 1, */

/*Resources and groups*/
insert into groups (id, name) values(1, 'search-engines');
insert into groups (id, name) values(2, 'vsc');
insert into groups (id, name) values(3, 'fronetnd');

insert into resources (name) values('google.com');
insert into resources values(2, 'yandex.ru');
insert into resources values(3, 'bing.com');

insert into resources values(4, 'cloudflare.com', NULL, 1);

insert into resources (id, name, group_id, tags_id) values(5, 'github.com', 2, NULL);
UPDATE resources set tags_id = 2 where name = 'github.com';

insert into resources values(6, 'gitlab.com', 2);
UPDATE resources set tags_id = 2 where name = 'gitlab.com';



/*Tags*/
insert into tags (id, name) values(1, 'runet');
insert into tags (id, name) values(2, 'usa');










/*Rule*/
insert into rules (id, name) values(1, 'rule1');

INSERT INTO res2src values (1,1);

INSERT INTO grp2src values (2,1);
INSERT INTO grp2src values (2,1);
INSERT INTO grp2src values (2,1);

INSERT INTO netgrp2src values (1,1);
INSERT INTO netres2src values (1,1);

INSERT INTO grp2dst values (3,1);
INSERT INTO tags2dst (tags_id, rules_id) values (2,1);

INSERT INTO tags2src values (1,1);


insert into rules (id, name) values(2, 'rule2');
INSERT INTO grp2src values (1,2);
INSERT INTO grp2src values (2,2);
INSERT INTO tags2src values (1,2);
INSERT INTO grp2dst values (2,2);
INSERT INTO tags2dst values (2,2);
INSERT INTO tags2dst values (2,2);
INSERT INTO netres2dst values (4,2);
INSERT INTO netres2dst values (5,2);

SELECT rules.id, SRC_GROUP.src_name, rules.name, DST_GROUP.dst_name
 FROM rules
 LEFT JOIN  (
    SELECT grp2src.rules_id, groups.name as src_name from groups join grp2src on groups.id = grp2src.groups_id 
        UNION 
    SELECT tags2src.rules_id, tags.name as src_name from tags join tags2src on tags.id = tags2src.tags_id
        UNION 
    SELECT netres2src.rules_id, netresources.name::TEXT  as src_name  from netres2src join netresources on netresources.id = netres2src.netresources_id
 ) AS SRC_GROUP ON rules.id = SRC_GROUP.rules_id
LEFT JOIN  (
    SELECT grp2dst.rules_id, groups.name as dst_name from groups join grp2dst on groups.id = grp2dst.groups_id)
    AS DST_GROUP ON rules.id = DST_GROUP.rules_id;


/* IP -> fqdn -> Contained 
sends IP and fqdn to server
PROBLEM here that I cast networks/ips as text and then return it as a text.
which could be a problem to define in which table query for a dst.
+----+-------------------+
| id | name              |
|----+-------------------|
| 5  | 140.82.0.0/8      |
| 2  | usa               |
| 1  | internal-networks |
| 4  | 140.82.121.4/32   |
| 2  | vsc               |
+----+-------------------+
SELECT 5
Time: 0.016s
Probably a good idea to split these requests.
This will solve the problem with different types and same ID's as seen above.


SELECT groups.id, groups.name as group_name FROM
    (select * from resources where name = 'github.com') as resource 
JOIN groups 
    ON resource.group_id = groups.id

UNION
    SELECT tags.id as tags_id, tags.name FROM
        (select * from resources where name = 'github.com') as resource 
    JOIN tags 
        ON resource.tags_id = tags.id

UNION
    SELECT id, name::TEXT FROM 
        (select id, name from netresources where name >>= '140.82.121.4'::INET) as resource

UNION
    SELECT netgroups.id, netgroups.name FROM
        (select * from netresources where name >>= '140.82.121.4'::INET) as resource 
    JOIN netgroups 
        ON resource.netgroup_id = netgroups.id
*/




/*
SELECT groups.id, groups.name as groups FROM
    (select * from resources where name = 'github.com') as resource
JOIN groups 
    ON resource.group_id = groups.id;
*/

/*
-- Получаю список групп, тегов, сетевых групп, ресурсов и сетевых ресурсов в которых
-- Состоит IP и FQDN
-- Method Contained
-- На выходе получаю несколько таблиц
-- Далее используя IDшники этих ресурсов я могу поJOIN-нить их на something2dst,
-- чтобы получить ID правил

 +----+--------+
| id | groups |
|----+--------|
| 2  | vsc    |
+----+--------+
SELECT 1
+----+------+
| id | tags |
|----+------|
| 2  | usa  |
+----+------+
SELECT 1
+----+-----------------+
| id | networks        |
|----+-----------------|
| 4  | 140.82.121.4/32 |
| 5  | 140.82.0.0/8    |
+----+-----------------+
SELECT 2
+----+-------------------+
| id | netgroups         |
|----+-------------------|
| 1  | internal-networks |
| 1  | internal-networks |
+----+-------------------+
SELECT 2
 */
SELECT groups.id, groups.name as groups FROM resources
    JOIN groups ON resources.group_id = groups.id
    AND resources.name = 'github.com';

SELECT tags.id, tags.name as tags from resources
    JOIN res2tags on resources.id = res2tags.resources_id
    JOIN tags on tags_id = tags.id
    AND resources.name = 'github.com';

SELECT id, name::TEXT as networks FROM 
    (select id, name from netresources where name >>= '140.82.121.4'::INET) as resource;

SELECT netgroups.id, netgroups.name as netgroups FROM
    (select * from netresources where name >>= '140.82.121.4'::INET) as resource 
JOIN netgroups 
    ON resource.netgroup_id = netgroups.id;


/* LEGACY fqdn -> ContaineS
/* LEGACY ContainS by fqdn for GROUPS only */

SELECT * FROM grp2dst
    JOIN rules ON grp2dst.rules_id = rules.id AND
        (SELECT groups.id as groups FROM (select * from resources where name = 'gitlab.com') as resource
    JOIN groups ON resource.group_id = groups.id) = rules.id

LEFT JOIN grp2src on rules.id = grp2src.rules_id
LEFT JOIN groups on grp2src.groups_id = groups.id
LEFT JOIN res2src on rules.id = res2src.rules_id
LEFT JOIN resources on res2src.resources_id = resources.id
LEFT JOIN tags2src on rules.id = tags2src.rules_id
LEFT JOIN tags on tags2src.tags_id = tags.id
LEFT JOIN netgrp2src on rules.id = netgrp2src.rules_id
LEFT JOIN netgroups on netgrp2src.netgroups_id = netgroups.id
LEFT JOIN netres2src on rules.id = netres2src.rules_id
LEFT JOIN netresources on netres2src.netresources_id = netresources.id;


/* LEGACY ContainS by fqdn for tags */
SELECT rules.id,
       src_grp.name as src_grp,
       src_tags.name as src_tags,
       src_netgrp.name as src_netgrp,
       src_res.name::inet as src_res,
       src_res.name as src_res,
       rules.name, dst_tags.name
FROM tags2dst as tags_two_dst
    JOIN rules ON tags_two_dst.rules_id = rules.id AND
        (SELECT tags.id FROM (SELECT * from resources WHERE name = 'gitlab.com') as resource
    JOIN tags ON resource.tags_id = tags.id) = rules.id
    JOIN tags2dst on rules.id = tags2dst.rules_id -- OBTAINING DST
    JOIN tags as dst_tags on tags2dst.tag_id = dst_tags.id -- OBTAINING DST
    LEFT JOIN grp2src on rules.id = grp2src.rules_id
    LEFT JOIN groups as src_grp on grp2src.groups_id = src_grp.id
    LEFT JOIN res2src on rules.id = res2src.rules_id
    LEFT JOIN resources as src_res on res2src.resources_id = src_res.id
    LEFT JOIN tags2src on rules.id = tags2src.rules_id
    LEFT JOIN tags as src_tags on tags2src.tags_id = src_tags.id
    LEFT JOIN netgrp2src on rules.id = netgrp2src.rules_id
    LEFT JOIN netgroups as src_netgrp on netgrp2src.netgroups_id = src_netgrp.id
    LEFT JOIN netres2src on rules.id = netres2src.rules_id
    LEFT JOIN netresources as src_netres on netres2src.netresources_id = src_netres.id

union
/* ContainS by IP for net-resources */
SELECT rules.id,
       src_grp.name as src_grp,
       src_tags.name as src_tags,
       src_netgrp.name as src_netgrp,
       src_res.name::inet as src_res,
       src_res.name as src_res,
       rules.name,
       netres_dst.name::TEXT as netres_dst
FROM netres2dst
    JOIN rules ON netres2dst.rules_id = rules.id -- OBTAINING DST
    JOIN netresources as netres_dst on netres2dst.netres_id = netres_dst.id -- OBTAINING DST
    AND netres_dst.name >>= '140.82.121.4'::inet -- OBTAINING DST
    LEFT JOIN grp2src on rules.id = grp2src.rules_id
    LEFT JOIN groups as src_grp on grp2src.groups_id = src_grp.id
    LEFT JOIN res2src on rules.id = res2src.rules_id
    LEFT JOIN resources as src_res on res2src.resources_id = src_res.id
    LEFT JOIN tags2src on rules.id = tags2src.rules_id
    LEFT JOIN tags as src_tags on tags2src.tags_id = src_tags.id
    LEFT JOIN netgrp2src on rules.id = netgrp2src.rules_id
    LEFT JOIN netgroups as src_netgrp on netgrp2src.netgroups_id = src_netgrp.id
    LEFT JOIN netres2src on rules.id = netres2src.rules_id
    LEFT JOIN netresources as src_netres on netres2src.netresources_id = src_netres.id;

LEGACY */



/* fqdn -> ContaineS */
-- gets rule id by resource's name via GROUPS
SELECT rules.id as id FROM
    (select * from resources where name = 'github.com') as resource
        JOIN groups ON resource.group_id = groups.id
    JOIN grp2dst on groups.id = grp2dst.groups_id
    JOIN rules on rules.id = grp2dst.rules_id

-- gets rule id by resource's name via RESOURCE
UNION
SELECT rules.id as id from resources
    JOIN res2dst on resources.id = res2dst.resources_id
    JOIN rules on res2dst.rules_id = rules.id
    AND resources.name = 'github.com'

-- gets rule id by resource's name via TAGS
UNION
SELECT rules.id from resources
    JOIN res2tags on resources.id = res2tags.resources_id
    JOIN tags on res2tags.tags_id = tags.id
    JOIN tags2dst on tags.id = tags2dst.tag_id
    JOIN rules on tags2dst.rules_id = rules.id
    AND resources.name = 'github.com'

-- gets rule id by resource's name via NETRESOURCE
UNION
SELECT rules.id as id from netresources
    JOIN netres2dst on netresources.id = netres2dst.rules_id
    JOIN rules on netres2dst.rules_id = rules.id
    AND netresources.name >>= '140.82.121.4'::inet
-- gets rule id by resource's name via NETGROUPS
UNION
SELECT r.id from netresources
    JOIN netgroups on netresources.netgroup_id = netgroups.id
    JOIN netgrp2dst n2d on netgroups.id = n2d.netgroups_id
    JOIN rules r on n2d.rules_id = r.id
    AND netresources.name && '140.82.121.4'::inet;







/*
Использя
Gets rules by id(s)
*/
SELECT
    rules.id,
    src_grp.name as src_grp,
    src_tags.name as src_tags,
    src_netgrp.name as src_netgrp,
    src_res.name as src_res,
    src_netres.name::inet as src_netres,
    rules.name,
    dst_grp.name as dst_grp,
    dst_tags.name as dst_tags,
    dst_netgrp.name as dst_netgrp,
    dst_res.name as dst_res,
    dst_netres.name::inet as dst_netres
FROM rules
LEFT JOIN grp2src on rules.id = grp2src.rules_id
LEFT JOIN res2src on rules.id = res2src.rules_id
LEFT JOIN groups as src_grp on grp2src.groups_id = src_grp.id
LEFT JOIN resources as src_res on res2src.resources_id = src_res.id
LEFT JOIN tags2src on rules.id = tags2src.rules_id
LEFT JOIN tags as src_tags on tags2src.tags_id = src_tags.id
LEFT JOIN netgrp2src on rules.id = netgrp2src.rules_id
LEFT JOIN netgroups as src_netgrp on netgrp2src.netgroups_id = src_netgrp.id
LEFT JOIN netres2src on rules.id = netres2src.rules_id
LEFT JOIN netresources as src_netres on netres2src.netresources_id = src_netres.id



LEFT JOIN grp2dst on rules.id = grp2dst.rules_id
LEFT JOIN groups as dst_grp on grp2dst.rules_id = dst_grp.id

LEFT JOIN res2dst on rules.id = res2dst.rules_id
LEFT JOIN resources as dst_res on res2dst.resources_id = dst_res.id

LEFT JOIN tags2dst on rules.id = tags2dst.rules_id
LEFT JOIN tags as dst_tags on tags2dst.tags_id = dst_tags.id

LEFT JOIN netgrp2dst on rules.id = netgrp2dst.rules_id
LEFT JOIN netgroups as dst_netgrp on netgrp2dst.netgroups_id = dst_netgrp.id

LEFT JOIN netres2dst on rules.id = netres2dst.rules_id
LEFT JOIN netresources as dst_netres on netres2dst.netresources_id = dst_netres.id
where rules.id in (26);
