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
insert into resources (id, name) values(1, 'name1');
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
    name TEXT,
    netgroup_id INT,
    CONSTRAINT netresources_name_uniq_const UNIQUE(name),
    CONSTRAINT netresources_fk 
        FOREIGN KEY (netgroup_id) REFERENCES netgroups(id)
);

CREATE TABLE netgrp2src (
    netgrp_id INT,
    src_id INT,
    CONSTRAINT rules_fk FOREIGN KEY (src_id) REFERENCES rules(id),
    CONSTRAINT groups_fk FOREIGN KEY (netgrp_id) REFERENCES netgroups(id)
);



insert into groups (id, name) values(1, 'src1');
insert into groups (id, name) values(2, 'src2');
insert into groups (id, name) values(3, 'dst3');

insert into rules (id, name) values(1, 'rule1');



INSERT INTO grp2src values (1,1);
INSERT INTO grp2src values (2,1);

INSERT INTO grp2dst values (3,1);



/*sub-Select for SRC 
SELECT grp2src.src_id, groups.name FROM groups JOIN grp2src ON groups.id = grp2src.grp_id
returns:
+--------+------+
| src_id | name |
|--------+------|
| 1      | src1 |
| 1      | src2 |
+--------+------+
*/


SELECT rules.id, SRC.src_name, rules.name, DST.dst_name
FROM rules
JOIN (select grp2src.src_id, groups.name as src_name from groups join grp2src on groups.id = grp2src.grp_id) AS SRC ON rules.id = SRC.src_id
JOIN (select grp2dst.dst_id, groups.name as dst_name from groups join grp2dst on groups.id = grp2dst.grp_id) AS DST on rules.id = DST.dst_id;
