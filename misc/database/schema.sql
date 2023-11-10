--
-- PostgreSQL database cluster dump
--

SET default_transaction_read_only = off;

SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;

--
-- Drop databases (except postgres and template1)
--





--
-- Drop roles
--

DROP ROLE postgres;


--
-- Roles
--

CREATE ROLE postgres;
ALTER ROLE postgres WITH SUPERUSER INHERIT CREATEROLE CREATEDB LOGIN REPLICATION BYPASSRLS PASSWORD 'md5738d021d4bc194576641fa9936656836';






--
-- Databases
--

--
-- Database "template1" dump
--

--
-- PostgreSQL database dump
--

-- Dumped from database version 12.12 (Debian 12.12-1.pgdg110+1)
-- Dumped by pg_dump version 12.16 (Ubuntu 12.16-0ubuntu0.20.04.1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

UPDATE pg_catalog.pg_database SET datistemplate = false WHERE datname = 'template1';
DROP DATABASE template1;
--
-- Name: template1; Type: DATABASE; Schema: -; Owner: postgres
--

CREATE DATABASE template1 WITH TEMPLATE = template0 ENCODING = 'UTF8' LC_COLLATE = 'en_US.utf8' LC_CTYPE = 'en_US.utf8';


ALTER DATABASE template1 OWNER TO postgres;

\connect template1

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: DATABASE template1; Type: COMMENT; Schema: -; Owner: postgres
--

COMMENT ON DATABASE template1 IS 'default template for new databases';


--
-- Name: template1; Type: DATABASE PROPERTIES; Schema: -; Owner: postgres
--

ALTER DATABASE template1 IS_TEMPLATE = true;


\connect template1

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: DATABASE template1; Type: ACL; Schema: -; Owner: postgres
--

REVOKE CONNECT,TEMPORARY ON DATABASE template1 FROM PUBLIC;
GRANT CONNECT ON DATABASE template1 TO PUBLIC;


--
-- PostgreSQL database dump complete
--

--
-- Database "postgres" dump
--

--
-- PostgreSQL database dump
--

-- Dumped from database version 12.12 (Debian 12.12-1.pgdg110+1)
-- Dumped by pg_dump version 12.16 (Ubuntu 12.16-0ubuntu0.20.04.1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

DROP DATABASE postgres;
--
-- Name: postgres; Type: DATABASE; Schema: -; Owner: postgres
--

CREATE DATABASE postgres WITH TEMPLATE = template0 ENCODING = 'UTF8' LC_COLLATE = 'en_US.utf8' LC_CTYPE = 'en_US.utf8';


ALTER DATABASE postgres OWNER TO postgres;

\connect postgres

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: DATABASE postgres; Type: COMMENT; Schema: -; Owner: postgres
--

COMMENT ON DATABASE postgres IS 'default administrative connection database';


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: groups; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.groups (
    id integer NOT NULL,
    name text
);


ALTER TABLE public.groups OWNER TO postgres;

--
-- Name: grp2dst; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.grp2dst (
    grp_id integer,
    dst_id integer
);


ALTER TABLE public.grp2dst OWNER TO postgres;

--
-- Name: grp2src; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.grp2src (
    grp_id integer,
    src_id integer
);


ALTER TABLE public.grp2src OWNER TO postgres;

--
-- Name: grp2src_backup; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.grp2src_backup (
    grp_id integer NOT NULL,
    src_id integer NOT NULL
);


ALTER TABLE public.grp2src_backup OWNER TO postgres;

--
-- Name: id_resources_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.id_resources_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER TABLE public.id_resources_seq OWNER TO postgres;

--
-- Name: netgroups; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.netgroups (
    id integer NOT NULL,
    name text
);


ALTER TABLE public.netgroups OWNER TO postgres;

--
-- Name: netgrp2dst; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.netgrp2dst (
    netgrp_id integer,
    dst_id integer
);


ALTER TABLE public.netgrp2dst OWNER TO postgres;

--
-- Name: netgrp2src; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.netgrp2src (
    netgrp_id integer,
    src_id integer
);


ALTER TABLE public.netgrp2src OWNER TO postgres;

--
-- Name: netres2dst; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.netres2dst (
    netres_id integer,
    dst_id integer
);


ALTER TABLE public.netres2dst OWNER TO postgres;

--
-- Name: netres2src; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.netres2src (
    netres_id integer,
    src_id integer
);


ALTER TABLE public.netres2src OWNER TO postgres;

--
-- Name: netresources; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.netresources (
    id integer NOT NULL,
    name inet,
    netgroup_id integer
);


ALTER TABLE public.netresources OWNER TO postgres;

--
-- Name: res2dst; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.res2dst (
    res_id integer,
    dst_id integer
);


ALTER TABLE public.res2dst OWNER TO postgres;

--
-- Name: res2src; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.res2src (
    res_id integer,
    src_id integer
);


ALTER TABLE public.res2src OWNER TO postgres;

--
-- Name: resources; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.resources (
    id integer NOT NULL,
    name text,
    group_id integer,
    tags_id integer
);


ALTER TABLE public.resources OWNER TO postgres;

--
-- Name: rules; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.rules (
    id integer NOT NULL,
    name text
);


ALTER TABLE public.rules OWNER TO postgres;

--
-- Name: tags; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.tags (
    id integer NOT NULL,
    name text
);


ALTER TABLE public.tags OWNER TO postgres;

--
-- Name: tags2dst; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.tags2dst (
    tag_id integer,
    dst_id integer
);


ALTER TABLE public.tags2dst OWNER TO postgres;

--
-- Name: tags2src; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.tags2src (
    tag_id integer,
    src_id integer
);


ALTER TABLE public.tags2src OWNER TO postgres;

--
-- Data for Name: groups; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.groups VALUES (1, 'search-engines');
INSERT INTO public.groups VALUES (2, 'vsc');
INSERT INTO public.groups VALUES (3, 'fronetnd');


--
-- Data for Name: grp2dst; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.grp2dst VALUES (3, 1);
INSERT INTO public.grp2dst VALUES (2, 2);


--
-- Data for Name: grp2src; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.grp2src VALUES (2, 1);
INSERT INTO public.grp2src VALUES (2, 1);
INSERT INTO public.grp2src VALUES (2, 1);
INSERT INTO public.grp2src VALUES (1, 2);
INSERT INTO public.grp2src VALUES (2, 2);


--
-- Data for Name: grp2src_backup; Type: TABLE DATA; Schema: public; Owner: postgres
--



--
-- Data for Name: netgroups; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.netgroups VALUES (1, 'internal-networks');
INSERT INTO public.netgroups VALUES (2, 'cvs-networks');


--
-- Data for Name: netgrp2dst; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.netgrp2dst VALUES (1, 2);


--
-- Data for Name: netgrp2src; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.netgrp2src VALUES (1, 1);


--
-- Data for Name: netres2dst; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.netres2dst VALUES (4, 2);
INSERT INTO public.netres2dst VALUES (5, 2);


--
-- Data for Name: netres2src; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.netres2src VALUES (1, 1);


--
-- Data for Name: netresources; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.netresources VALUES (1, '10.10.10.10/24', NULL);
INSERT INTO public.netresources VALUES (2, '10.10.0.0/8', NULL);
INSERT INTO public.netresources VALUES (3, '10.10.10.10', 1);
INSERT INTO public.netresources VALUES (4, '140.82.121.4', 1);
INSERT INTO public.netresources VALUES (5, '140.82.0.0/8', 1);


--
-- Data for Name: res2dst; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.res2dst VALUES (5, 2);


--
-- Data for Name: res2src; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.res2src VALUES (1, 1);


--
-- Data for Name: resources; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.resources VALUES (1, 'google.com', NULL, NULL);
INSERT INTO public.resources VALUES (2, 'yandex.ru', NULL, NULL);
INSERT INTO public.resources VALUES (3, 'bing.com', NULL, NULL);
INSERT INTO public.resources VALUES (4, 'cloudflare.com', NULL, 1);
INSERT INTO public.resources VALUES (5, 'github.com', 2, 2);
INSERT INTO public.resources VALUES (6, 'gitlab.com', 2, 2);


--
-- Data for Name: rules; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.rules VALUES (1, 'rule1');
INSERT INTO public.rules VALUES (2, 'rule2');


--
-- Data for Name: tags; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.tags VALUES (1, 'runet');
INSERT INTO public.tags VALUES (2, 'usa');


--
-- Data for Name: tags2dst; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.tags2dst VALUES (2, 1);
INSERT INTO public.tags2dst VALUES (2, 2);


--
-- Data for Name: tags2src; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.tags2src VALUES (1, 1);
INSERT INTO public.tags2src VALUES (1, 2);


--
-- Name: id_resources_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.id_resources_seq', 1, false);


--
-- Name: groups group_name_uniq_const; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.groups
    ADD CONSTRAINT group_name_uniq_const UNIQUE (name);


--
-- Name: groups group_pk; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.groups
    ADD CONSTRAINT group_pk PRIMARY KEY (id);


--
-- Name: netgroups netgroups_name_uniq_const; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netgroups
    ADD CONSTRAINT netgroups_name_uniq_const UNIQUE (name);


--
-- Name: netgroups netgroups_pk; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netgroups
    ADD CONSTRAINT netgroups_pk PRIMARY KEY (id);


--
-- Name: netresources netresources_name_uniq_const; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netresources
    ADD CONSTRAINT netresources_name_uniq_const UNIQUE (name);


--
-- Name: netresources netresources_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netresources
    ADD CONSTRAINT netresources_pkey PRIMARY KEY (id);


--
-- Name: resources resources_name_uniq_const; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.resources
    ADD CONSTRAINT resources_name_uniq_const UNIQUE (name);


--
-- Name: resources resources_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.resources
    ADD CONSTRAINT resources_pkey PRIMARY KEY (id);


--
-- Name: rules rule_name_uniq_const; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.rules
    ADD CONSTRAINT rule_name_uniq_const UNIQUE (name);


--
-- Name: rules rules_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.rules
    ADD CONSTRAINT rules_pkey PRIMARY KEY (id);


--
-- Name: tags tags_name_uniq_const; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.tags
    ADD CONSTRAINT tags_name_uniq_const UNIQUE (name);


--
-- Name: tags tags_pk; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.tags
    ADD CONSTRAINT tags_pk PRIMARY KEY (id);


--
-- Name: grp2src groups_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.grp2src
    ADD CONSTRAINT groups_fk FOREIGN KEY (grp_id) REFERENCES public.groups(id);


--
-- Name: grp2dst groups_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.grp2dst
    ADD CONSTRAINT groups_fk FOREIGN KEY (grp_id) REFERENCES public.groups(id);


--
-- Name: grp2src_backup groups_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.grp2src_backup
    ADD CONSTRAINT groups_fk FOREIGN KEY (grp_id) REFERENCES public.groups(id);


--
-- Name: netgrp2src net_groups_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netgrp2src
    ADD CONSTRAINT net_groups_fk FOREIGN KEY (netgrp_id) REFERENCES public.netgroups(id);


--
-- Name: netgrp2dst net_groups_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netgrp2dst
    ADD CONSTRAINT net_groups_fk FOREIGN KEY (netgrp_id) REFERENCES public.netgroups(id);


--
-- Name: netres2src net_resources_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netres2src
    ADD CONSTRAINT net_resources_fk FOREIGN KEY (netres_id) REFERENCES public.netresources(id);


--
-- Name: netres2dst net_resources_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netres2dst
    ADD CONSTRAINT net_resources_fk FOREIGN KEY (netres_id) REFERENCES public.netresources(id);


--
-- Name: netresources netresources_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netresources
    ADD CONSTRAINT netresources_fk FOREIGN KEY (netgroup_id) REFERENCES public.netgroups(id);


--
-- Name: res2src resources_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.res2src
    ADD CONSTRAINT resources_fk FOREIGN KEY (res_id) REFERENCES public.resources(id);


--
-- Name: res2dst resources_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.res2dst
    ADD CONSTRAINT resources_fk FOREIGN KEY (res_id) REFERENCES public.resources(id);


--
-- Name: resources resources_groups_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.resources
    ADD CONSTRAINT resources_groups_fk FOREIGN KEY (group_id) REFERENCES public.groups(id);


--
-- Name: resources resources_tags_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.resources
    ADD CONSTRAINT resources_tags_fk FOREIGN KEY (tags_id) REFERENCES public.tags(id);


--
-- Name: grp2src rules_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.grp2src
    ADD CONSTRAINT rules_fk FOREIGN KEY (src_id) REFERENCES public.rules(id);


--
-- Name: grp2dst rules_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.grp2dst
    ADD CONSTRAINT rules_fk FOREIGN KEY (dst_id) REFERENCES public.rules(id);


--
-- Name: res2src rules_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.res2src
    ADD CONSTRAINT rules_fk FOREIGN KEY (src_id) REFERENCES public.rules(id);


--
-- Name: res2dst rules_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.res2dst
    ADD CONSTRAINT rules_fk FOREIGN KEY (dst_id) REFERENCES public.rules(id);


--
-- Name: netgrp2src rules_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netgrp2src
    ADD CONSTRAINT rules_fk FOREIGN KEY (src_id) REFERENCES public.rules(id);


--
-- Name: netgrp2dst rules_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netgrp2dst
    ADD CONSTRAINT rules_fk FOREIGN KEY (dst_id) REFERENCES public.rules(id);


--
-- Name: netres2src rules_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netres2src
    ADD CONSTRAINT rules_fk FOREIGN KEY (src_id) REFERENCES public.rules(id);


--
-- Name: netres2dst rules_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netres2dst
    ADD CONSTRAINT rules_fk FOREIGN KEY (dst_id) REFERENCES public.rules(id);


--
-- Name: tags2src rules_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.tags2src
    ADD CONSTRAINT rules_fk FOREIGN KEY (src_id) REFERENCES public.rules(id);


--
-- Name: tags2dst rules_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.tags2dst
    ADD CONSTRAINT rules_fk FOREIGN KEY (dst_id) REFERENCES public.rules(id);


--
-- Name: grp2src_backup rules_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.grp2src_backup
    ADD CONSTRAINT rules_fk FOREIGN KEY (src_id) REFERENCES public.rules(id);


--
-- Name: tags2src tags_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.tags2src
    ADD CONSTRAINT tags_fk FOREIGN KEY (tag_id) REFERENCES public.tags(id);


--
-- Name: tags2dst tags_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.tags2dst
    ADD CONSTRAINT tags_fk FOREIGN KEY (tag_id) REFERENCES public.tags(id);


--
-- PostgreSQL database dump complete
--

--
-- PostgreSQL database cluster dump complete
--

