
CREATE TABLE rules (
                       id INT PRIMARY KEY,
                       name TEXT NOT NULL,
                       CONSTRAINT rule_name_uniq_const UNIQUE(name)
);

/*CREATE SEQUENCE id_resources_seq;*/
CREATE TABLE resources (
                           id INT PRIMARY KEY,
                           name TEXT NOT NULL,
                           group_id INT,
                           tags_id INT,
                           CONSTRAINT resources_name_uniq_const UNIQUE(name),
                           CONSTRAINT resources_groups_fk
                               FOREIGN KEY (group_id) REFERENCES groups(id),
                           CONSTRAINT resources_tags_fk
                               FOREIGN KEY (tags_id) REFERENCES tags(id)
);


CREATE TABLE groups (
                        id INT,
                        name TEXT NOT NULL,
                        CONSTRAINT group_name_uniq_const UNIQUE(name),
                        CONSTRAINT group_pk PRIMARY KEY(id)
);


CREATE TABLE tags (
                      id INT,
                      name TEXT NOT NULL,
                      CONSTRAINT tags_name_uniq_const UNIQUE(name),
                      CONSTRAINT tags_pk PRIMARY KEY(id)
);

CREATE TABLE netgroups (
                           id INT,
                           name TEXT NOT NULL,
                           CONSTRAINT netgroups_name_uniq_const UNIQUE(name),
                           CONSTRAINT netgroups_pk PRIMARY KEY(id)
);


CREATE TABLE netresources (
                              id INT PRIMARY KEY,
                              name inet,
                              netgroup_id INT,
                              CONSTRAINT netresources_name_uniq_const UNIQUE(name),
                              CONSTRAINT netresources_fk
                                  FOREIGN KEY (netgroup_id) REFERENCES netgroups(id)
);


CREATE TABLE tags2src (
                          tags_id INT NOT NULL,
                          rules_id INT NOT NULL,
                          CONSTRAINT rules_fk FOREIGN KEY (rules_id) REFERENCES rules(id),
                          CONSTRAINT tags_fk FOREIGN KEY (tags_id) REFERENCES tags(id)
);


CREATE TABLE tags2dst (
                          tags_id INT NOT NULL,
                          rules_id INT NOT NULL,
                          CONSTRAINT rules_fk FOREIGN KEY (rules_id) REFERENCES rules(id),
                          CONSTRAINT tags_fk FOREIGN KEY (tags_id) REFERENCES tags(id)
);

CREATE TABLE res2tags (
                          tags_id INT NOT NULL,
                          resources_id INT NOT NULL,
                          CONSTRAINT resources_fk FOREIGN KEY (resources_id) REFERENCES resources(id),
                          CONSTRAINT tags_fk FOREIGN KEY (tags_id) REFERENCES tags(id)
);




CREATE TABLE grp2src (
                         groups_id INT NOT NULL, -- NOT NULL
                         rules_id INT NOT NULL, -- NOT NULL
                         CONSTRAINT rules_fk FOREIGN KEY (rules_id) REFERENCES rules(id),
                         CONSTRAINT groups_fk FOREIGN KEY (groups_id) REFERENCES groups(id)
);


CREATE TABLE grp2dst (
                         groups_id INT NOT NULL,
                         rules_id INT NOT NULL,
                         CONSTRAINT rules_fk FOREIGN KEY (rules_id) REFERENCES rules(id),
                         CONSTRAINT groups_fk FOREIGN KEY (groups_id) REFERENCES groups(id)
);


CREATE TABLE res2src (
                         resources_id INT NOT NULL,
                         rules_id INT NOT NULL,
                         CONSTRAINT rules_fk FOREIGN KEY (rules_id) REFERENCES rules(id),
                         CONSTRAINT resources_fk FOREIGN KEY (resources_id) REFERENCES resources(id)
);

CREATE TABLE res2dst (
                         resources_id INT NOT NULL,
                         rules_id INT NOT NULL,
                         CONSTRAINT rules_fk FOREIGN KEY (rules_id) REFERENCES rules(id),
                         CONSTRAINT resources_fk FOREIGN KEY (resources_id) REFERENCES resources(id)
);





CREATE TABLE netgrp2src (
                            netgroups_id INT NOT NULL,
                            rules_id INT NOT NULL,
                            CONSTRAINT rules_fk FOREIGN KEY (rules_id) REFERENCES rules(id),
                            CONSTRAINT net_groups_fk FOREIGN KEY (netgroups_id) REFERENCES netgroups(id)
);


CREATE TABLE netgrp2dst (
                            netgroups_id INT NOT NULL,
                            rules_id INT NOT NULL,
                            CONSTRAINT rules_fk FOREIGN KEY (rules_id) REFERENCES rules(id),
                            CONSTRAINT net_groups_fk FOREIGN KEY (netgroups_id) REFERENCES netgroups(id)
);



CREATE TABLE netres2src (
                            netresources_id INT NOT NULL,
                            rules_id INT NOT NULL,
                            CONSTRAINT rules_fk FOREIGN KEY (rules_id) REFERENCES rules(id),
                            CONSTRAINT net_resources_fk FOREIGN KEY (netresources_id) REFERENCES netresources(id)
);

CREATE TABLE netres2dst (
                            netresources_id INT NOT NULL,
                            rules_id INT NOT NULL,
                            CONSTRAINT rules_fk FOREIGN KEY (rules_id) REFERENCES rules(id),
                            CONSTRAINT net_resources_fk FOREIGN KEY (netresources_id) REFERENCES netresources(id)
);





/*
Зная IP или FQDN можно получить список rule.id, чтобы после этого собрать правила со всеми SRC и DST
На выходе получаю rules.id
*/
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
                         JOIN tags2dst on tags.id = tags2dst.tags_id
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




/* Получив в прошлом запросе список ID-ников правил могу собрать правила
На выходе получаю список правил для IP и FQDN от котого пришел запрос.
   */
-- gets rule id by resource's name via GROUPS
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
where rules.id in (1, 2);







