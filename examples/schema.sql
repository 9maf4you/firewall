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
    tag_id INT,
    src_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (src_id) REFERENCES rules(id),
    CONSTRAINT tags_fk FOREIGN KEY (tag_id) REFERENCES tags(id)
);


CREATE TABLE tags2dst (
    tag_id INT,
    dst_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (dst_id) REFERENCES rules(id),
    CONSTRAINT tags_fk FOREIGN KEY (tag_id) REFERENCES tags(id)
);

CREATE TABLE groups (
    id INT,
    name TEXT,
    CONSTRAINT group_name_uniq_const UNIQUE(name),
    CONSTRAINT group_pk PRIMARY KEY(id)
);



CREATE TABLE grp2src (
    grp_id INT,
    src_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (src_id) REFERENCES rules(id),
    CONSTRAINT groups_fk FOREIGN KEY (grp_id) REFERENCES groups(id)
);


CREATE TABLE grp2dst (
    grp_id INT,
    dst_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (dst_id) REFERENCES rules(id),
    CONSTRAINT groups_fk FOREIGN KEY (grp_id) REFERENCES groups(id)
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
    res_id INT,
    src_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (src_id) REFERENCES rules(id),
    CONSTRAINT resources_fk FOREIGN KEY (res_id) REFERENCES resources(id)
);

CREATE TABLE res2dst (
    res_id INT,
    dst_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (dst_id) REFERENCES rules(id),
    CONSTRAINT resources_fk FOREIGN KEY (res_id) REFERENCES resources(id)
);




CREATE TABLE netgroups (
    id INT,
    name TEXT,
    CONSTRAINT netgroups_name_uniq_const UNIQUE(name),
    CONSTRAINT netgroups_pk PRIMARY KEY(id)
);

CREATE TABLE netgrp2src (
    netgrp_id INT,
    src_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (src_id) REFERENCES rules(id),
    CONSTRAINT net_groups_fk FOREIGN KEY (netgrp_id) REFERENCES netgroups(id)
);


CREATE TABLE netgrp2dst (
    netgrp_id INT,
    dst_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (dst_id) REFERENCES rules(id),
    CONSTRAINT net_groups_fk FOREIGN KEY (netgrp_id) REFERENCES netgroups(id)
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
    netres_id INT,
    src_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (src_id) REFERENCES rules(id),
    CONSTRAINT net_resources_fk FOREIGN KEY (netres_id) REFERENCES netresources(id)
);

CREATE TABLE netres2dst (
    netres_id INT,
    dst_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (dst_id) REFERENCES rules(id),
    CONSTRAINT net_resources_fk FOREIGN KEY (netres_id) REFERENCES netresources(id)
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
insert into netresources values(3, '10.10.10.10', 1);       /* 3, */
insert into netresources values(4, '140.82.121.4', 1);       /* 3,4 */
insert into netresources values(4, '140.82/8', 1);       /* 3,4 */
COMMIT;


/*Resources and groups*/
insert into groups (id, name) values(1, 'search-engines');
insert into groups (id, name) values(2, 'vsc');
insert into groups (id, name) values(3, 'fronetnd');

insert into resources values(1, 'google.com');
insert into resources values(2, 'yandex.ru');
insert into resources values(3, 'bing.com');

insert into resources values(4, 'cloudflare.com', NULL, 1);

insert into resources values(5, 'github.com', 2);
insert into resources values(6, 'gitlab.com', 2);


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

INSERT INTO tags2src values (1,1);


insert into rules (id, name) values(2, 'rule2');
INSERT INTO grp2src values (1,2);
INSERT INTO grp2src values (2,2);
INSERT INTO tags2src values (1,2);
INSERT INTO grp2dst values (2,2);


SELECT rules.id, SRC_GROUP.src_name, rules.name, DST_GROUP.dst_name
 FROM rules
 LEFT JOIN  (
    SELECT grp2src.src_id, groups.name as src_name from groups join grp2src on groups.id = grp2src.grp_id 
        UNION 
    SELECT tags2src.src_id, tags.name as src_name from tags join tags2src on tags.id = tags2src.tag_id
        UNION 
    SELECT netres2src.src_id, netresources.name::TEXT  as src_name  from netres2src join netresources on netresources.id = netres2src.netres_id
 ) AS SRC_GROUP ON rules.id = SRC_GROUP.src_id
LEFT JOIN  (
    SELECT grp2dst.dst_id, groups.name as dst_name from groups join grp2dst on groups.id = grp2dst.grp_id) 
    AS DST_GROUP ON rules.id = DST_GROUP.dst_id;


/* IP -> fqdn -> Contained 
sends IP and fqdn to server
PROBLEM here that I cast networks/ips as text and then return it as a text.
which could be a problem to define in which table query for a dst.
+-------------------+
| name              |
|-------------------|
| vsc               |
| 140.82.0.0/8      |
| 140.82.121.4/32   |
| internal-networks |
| usa               |
+-------------------+
*/
SELECT groups.name FROM
    (select * from resources where name = 'github.com') as resource 
JOIN groups 
    ON resource.group_id = groups.id

UNION
    SELECT tags.name FROM
        (select * from resources where name = 'github.com') as resource 
    JOIN tags 
        ON resource.tags_id = tags.id

UNION
    SELECT name::TEXT FROM 
        (select name from netresources where name >>= '140.82.121.4'::INET) as resource

UNION
    SELECT netgroups.name FROM
        (select * from netresources where name >>= '140.82.121.4'::INET) as resource 
    JOIN netgroups 
        ON resource.netgroup_id = netgroups.id


