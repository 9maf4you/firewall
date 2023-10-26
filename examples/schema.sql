CREATE TABLE groups (
    id INT,
    name TEXT,
    CONSTRAINT group_name_uniq_const UNIQUE(name),
    CONSTRAINT group_pk PRIMARY KEY(id)
);


/*CREATE SEQUENCE id_resources_seq;*/
CREATE TABLE resources (
    id INT PRIMARY KEY,
    name TEXT,
    group_id INT,
    CONSTRAINT resources_name_uniq_const UNIQUE(name),
    CONSTRAINT resources_fk 
        FOREIGN KEY (group_id) REFERENCES groups(id)
);

/*
проверка на FK. не должен создать
insert into resources (id, name, group_id) values(1, 'name1', 1);
insert into groups (id, name) values(1, 'name');
*/






CREATE TABLE rules (
    id INT PRIMARY KEY,
    name TEXT,
    CONSTRAINT rule_name_uniq_const UNIQUE(name)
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


CREATE TABLE netgroups (
    id INT,
    name TEXT,
    CONSTRAINT netgroups_name_uniq_const UNIQUE(name),
    CONSTRAINT netgroups_pk PRIMARY KEY(id)
);


/*CREATE SEQUENCE id_resources_seq;*/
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

CREATE TABLE netgrp2src (
    netgrp_id INT,
    src_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (src_id) REFERENCES rules(id),
    CONSTRAINT net_groups_fk FOREIGN KEY (netgrp_id) REFERENCES netgroups(id)
);


CREATE TABLE res2src (
    res_id INT,
    src_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (src_id) REFERENCES rules(id),
    CONSTRAINT resources_fk FOREIGN KEY (res_id) REFERENCES resources(id)
);






/*Network and Network groups*/
insert into netresources (id, name) values(1, '10.10.10.10/24');
insert into netresources (id, name) values(2, '10.10.0.0/8');

insert into netgroups (id, name) values(1, 'internal-networks');
insert into netresources (id, name) values(1, '10.10.10.10');



/*Resources and groups*/
insert into resources values(1, 'google.com');
insert into resources values(2, 'yandex.ru');

insert into groups values(1, 'search-engines', 1);
insert into groups (id, name) values(2, 'src2');
insert into groups (id, name) values(3, 'dst3');




/*Rule*/
insert into rules (id, name) values(1, 'rule1');

INSERT INTO res2src values (1,1);

INSERT INTO grp2src values (2,1);
INSERT INTO grp2src values (2,1);
INSERT INTO grp2src values (2,1);

INSERT INTO netgrp2src values (1,1);
INSERT INTO netres2src values (1,1);

INSERT INTO grp2dst values (3,1);



SELECT rules.id, SRC_GROUP.src_name, SRC_NET_RES.src_name, rules.name, DST_GROUP.dst_name
 FROM rules
 LEFT JOIN  (select grp2src.src_id, groups.name as src_name from groups join grp2src on groups.id = grp2src.grp_id) AS SRC_GROUP ON rules.id = SRC_GROUP.src_id
 LEFT JOIN  (select netres2src.src_id, netresources.name as src_name from netres2src join netresources on netresources.id = netres2src.netres_id) AS SRC_NET_RES ON rules.id = SRC_NET_RES.src_id
 LEFT JOIN  (select grp2dst.dst_id, groups.name as dst_name from groups join grp2dst on groups.id = grp2dst.grp_id) AS DST_GROUP on rules.id = DST_GROUP.dst_id;

/*JOIN (select grp2dst.dst_id, groups.name as dst_name from groups join grp2dst on groups.id = grp2dst.grp_id) AS DST on rules.id = DST.dst_id;