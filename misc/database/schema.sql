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
    id bigint NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    name text NOT NULL
);


ALTER TABLE public.groups OWNER TO postgres;

--
-- Name: groups_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.groups_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER TABLE public.groups_id_seq OWNER TO postgres;

--
-- Name: groups_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.groups_id_seq OWNED BY public.groups.id;


--
-- Name: grp2dst; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.grp2dst (
    groups_id bigint NOT NULL,
    rules_id bigint NOT NULL
);


ALTER TABLE public.grp2dst OWNER TO postgres;

--
-- Name: grp2src; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.grp2src (
    groups_id bigint NOT NULL,
    rules_id bigint NOT NULL
);


ALTER TABLE public.grp2src OWNER TO postgres;

--
-- Name: netgroups; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.netgroups (
    id bigint NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    name text NOT NULL
);


ALTER TABLE public.netgroups OWNER TO postgres;

--
-- Name: netgroups_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.netgroups_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER TABLE public.netgroups_id_seq OWNER TO postgres;

--
-- Name: netgroups_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.netgroups_id_seq OWNED BY public.netgroups.id;


--
-- Name: netgrp2dst; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.netgrp2dst (
    netgroups_id bigint NOT NULL,
    rules_id bigint NOT NULL
);


ALTER TABLE public.netgrp2dst OWNER TO postgres;

--
-- Name: netgrp2src; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.netgrp2src (
    netgroups_id bigint NOT NULL,
    rules_id bigint NOT NULL
);


ALTER TABLE public.netgrp2src OWNER TO postgres;

--
-- Name: netres2dst; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.netres2dst (
    netresources_id bigint NOT NULL,
    rules_id bigint NOT NULL
);


ALTER TABLE public.netres2dst OWNER TO postgres;

--
-- Name: netres2src; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.netres2src (
    netresources_id bigint NOT NULL,
    rules_id bigint NOT NULL
);


ALTER TABLE public.netres2src OWNER TO postgres;

--
-- Name: netresources; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.netresources (
    id bigint NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    name inet NOT NULL,
    netgroup_id bigint
);


ALTER TABLE public.netresources OWNER TO postgres;

--
-- Name: netresources_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.netresources_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER TABLE public.netresources_id_seq OWNER TO postgres;

--
-- Name: netresources_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.netresources_id_seq OWNED BY public.netresources.id;


--
-- Name: res2dst; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.res2dst (
    resources_id bigint NOT NULL,
    rules_id bigint NOT NULL
);


ALTER TABLE public.res2dst OWNER TO postgres;

--
-- Name: res2src; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.res2src (
    rules_id bigint NOT NULL,
    resources_id bigint NOT NULL
);


ALTER TABLE public.res2src OWNER TO postgres;

--
-- Name: res2tags; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.res2tags (
    resources_id bigint NOT NULL,
    tags_id bigint NOT NULL
);


ALTER TABLE public.res2tags OWNER TO postgres;

--
-- Name: resources; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.resources (
    id bigint NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    name text,
    group_id bigint
);


ALTER TABLE public.resources OWNER TO postgres;

--
-- Name: resources_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.resources_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER TABLE public.resources_id_seq OWNER TO postgres;

--
-- Name: resources_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.resources_id_seq OWNED BY public.resources.id;


--
-- Name: rules; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.rules (
    id bigint NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    name text NOT NULL,
    prot text,
    opt text,
    comment text
);


ALTER TABLE public.rules OWNER TO postgres;

--
-- Name: rules_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.rules_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER TABLE public.rules_id_seq OWNER TO postgres;

--
-- Name: rules_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.rules_id_seq OWNED BY public.rules.id;


--
-- Name: tags; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.tags (
    id bigint NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    name text NOT NULL
);


ALTER TABLE public.tags OWNER TO postgres;

--
-- Name: tags2dst; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.tags2dst (
    tags_id bigint NOT NULL,
    rules_id bigint NOT NULL
);


ALTER TABLE public.tags2dst OWNER TO postgres;

--
-- Name: tags2src; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.tags2src (
    rules_id bigint NOT NULL,
    tags_id bigint NOT NULL
);


ALTER TABLE public.tags2src OWNER TO postgres;

--
-- Name: tags_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.tags_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER TABLE public.tags_id_seq OWNER TO postgres;

--
-- Name: tags_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.tags_id_seq OWNED BY public.tags.id;


--
-- Name: users; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.users (
    id bigint NOT NULL,
    created_at timestamp with time zone,
    updated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    name text,
    password bytea
);


ALTER TABLE public.users OWNER TO postgres;

--
-- Name: users_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.users_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER TABLE public.users_id_seq OWNER TO postgres;

--
-- Name: users_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.users_id_seq OWNED BY public.users.id;


--
-- Name: groups id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.groups ALTER COLUMN id SET DEFAULT nextval('public.groups_id_seq'::regclass);


--
-- Name: netgroups id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netgroups ALTER COLUMN id SET DEFAULT nextval('public.netgroups_id_seq'::regclass);


--
-- Name: netresources id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netresources ALTER COLUMN id SET DEFAULT nextval('public.netresources_id_seq'::regclass);


--
-- Name: resources id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.resources ALTER COLUMN id SET DEFAULT nextval('public.resources_id_seq'::regclass);


--
-- Name: rules id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.rules ALTER COLUMN id SET DEFAULT nextval('public.rules_id_seq'::regclass);


--
-- Name: tags id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.tags ALTER COLUMN id SET DEFAULT nextval('public.tags_id_seq'::regclass);


--
-- Name: users id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.users ALTER COLUMN id SET DEFAULT nextval('public.users_id_seq'::regclass);


--
-- Data for Name: groups; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.groups VALUES (1, NULL, NULL, NULL, 'search-engines');
INSERT INTO public.groups VALUES (2, NULL, NULL, NULL, 'vsc');
INSERT INTO public.groups VALUES (3, NULL, NULL, NULL, 'fronetnd');


--
-- Data for Name: grp2dst; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.grp2dst VALUES (3, 1);
INSERT INTO public.grp2dst VALUES (2, 2);


--
-- Data for Name: grp2src; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.grp2src VALUES (2, 1);
INSERT INTO public.grp2src VALUES (1, 2);
INSERT INTO public.grp2src VALUES (2, 2);


--
-- Data for Name: netgroups; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.netgroups VALUES (1, NULL, NULL, NULL, 'internal-networks');
INSERT INTO public.netgroups VALUES (2, NULL, NULL, NULL, 'cvs-networks');


--
-- Data for Name: netgrp2dst; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.netgrp2dst VALUES (1, 2);


--
-- Data for Name: netgrp2src; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.netgrp2src VALUES (1, 1);
INSERT INTO public.netgrp2src VALUES (2, 26);


--
-- Data for Name: netres2dst; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.netres2dst VALUES (4, 2);
INSERT INTO public.netres2dst VALUES (5, 2);
INSERT INTO public.netres2dst VALUES (5, 26);


--
-- Data for Name: netres2src; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.netres2src VALUES (1, 1);


--
-- Data for Name: netresources; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.netresources VALUES (1, NULL, NULL, NULL, '10.10.10.10/24', NULL);
INSERT INTO public.netresources VALUES (2, NULL, NULL, NULL, '10.10.0.0/8', NULL);
INSERT INTO public.netresources VALUES (3, NULL, NULL, NULL, '10.10.10.10', 1);
INSERT INTO public.netresources VALUES (4, NULL, NULL, NULL, '140.82.121.4', 1);
INSERT INTO public.netresources VALUES (5, NULL, NULL, NULL, '140.82.0.0/8', 1);


--
-- Data for Name: res2dst; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.res2dst VALUES (5, 2);
INSERT INTO public.res2dst VALUES (1, 26);
INSERT INTO public.res2dst VALUES (5, 26);


--
-- Data for Name: res2src; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.res2src VALUES (26, 1);
INSERT INTO public.res2src VALUES (26, 5);


--
-- Data for Name: res2tags; Type: TABLE DATA; Schema: public; Owner: postgres
--



--
-- Data for Name: resources; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.resources VALUES (2, NULL, NULL, NULL, 'yandex.ru', NULL);
INSERT INTO public.resources VALUES (3, NULL, NULL, NULL, 'bing.com', NULL);
INSERT INTO public.resources VALUES (4, NULL, NULL, NULL, 'cloudflare.com', NULL);
INSERT INTO public.resources VALUES (5, NULL, NULL, NULL, 'github.com', 2);
INSERT INTO public.resources VALUES (6, NULL, NULL, NULL, 'gitlab.com', 2);
INSERT INTO public.resources VALUES (1, NULL, '2023-12-07 21:07:21.780304+00', NULL, 'google.com', NULL);


--
-- Data for Name: rules; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.rules VALUES (1, NULL, NULL, NULL, 'rule1', NULL, NULL, NULL);
INSERT INTO public.rules VALUES (2, NULL, NULL, NULL, 'rule2', NULL, NULL, NULL);
INSERT INTO public.rules VALUES (3, '2023-12-05 22:24:36.844649+00', '2023-12-05 22:24:36.844649+00', NULL, 'testCreateRule', NULL, NULL, NULL);
INSERT INTO public.rules VALUES (15, '2023-12-05 22:56:48.30802+00', '2023-12-05 22:56:48.30802+00', NULL, 'testCreateRule2', NULL, NULL, NULL);
INSERT INTO public.rules VALUES (17, '2023-12-05 22:59:11.36899+00', '2023-12-05 22:59:11.36899+00', NULL, 'testCreateRule3', NULL, NULL, NULL);
INSERT INTO public.rules VALUES (22, '2023-12-07 19:53:01.168905+00', '2023-12-07 21:02:12.779909+00', NULL, 'testCreateRule6', NULL, NULL, NULL);
INSERT INTO public.rules VALUES (26, '2023-12-07 20:04:24.571526+00', '2023-12-13 21:31:34.285406+00', NULL, 'testCreateRule9', NULL, NULL, NULL);
INSERT INTO public.rules VALUES (13, '2023-12-05 22:52:58.334143+00', '2023-12-07 21:11:06.462892+00', NULL, 'testCreateRule1', NULL, NULL, NULL);
INSERT INTO public.rules VALUES (28, '2023-12-07 20:06:16.443056+00', '2023-12-09 19:07:41.102989+00', NULL, 'testCreateRule10', NULL, NULL, NULL);
INSERT INTO public.rules VALUES (20, '2023-12-07 19:50:19.929907+00', '2023-12-09 19:08:17.071144+00', NULL, 'testCreateRule5', NULL, NULL, NULL);


--
-- Data for Name: tags; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.tags VALUES (1, NULL, NULL, NULL, 'runet');
INSERT INTO public.tags VALUES (2, NULL, NULL, NULL, 'usa');


--
-- Data for Name: tags2dst; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.tags2dst VALUES (2, 1);
INSERT INTO public.tags2dst VALUES (2, 2);
INSERT INTO public.tags2dst VALUES (1, 26);
INSERT INTO public.tags2dst VALUES (2, 26);


--
-- Data for Name: tags2src; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.tags2src VALUES (26, 1);
INSERT INTO public.tags2src VALUES (26, 2);


--
-- Data for Name: users; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.users VALUES (1, '2023-12-05 22:23:00.551942+00', '2023-12-05 22:23:00.551942+00', NULL, 'user1', '\x243261243130246865624e3733533548304e6e4d58484e46727771684f7477363672307a4c75544875796d676e344b54743574694d764c3250586336');


--
-- Name: groups_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.groups_id_seq', 3, true);


--
-- Name: netgroups_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.netgroups_id_seq', 2, true);


--
-- Name: netresources_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.netresources_id_seq', 5, true);


--
-- Name: resources_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.resources_id_seq', 6, true);


--
-- Name: rules_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.rules_id_seq', 28, true);


--
-- Name: tags_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.tags_id_seq', 2, true);


--
-- Name: users_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.users_id_seq', 19, true);


--
-- Name: groups groups_name_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.groups
    ADD CONSTRAINT groups_name_key UNIQUE (name);


--
-- Name: groups groups_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.groups
    ADD CONSTRAINT groups_pkey PRIMARY KEY (id);


--
-- Name: grp2dst grp2dst_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.grp2dst
    ADD CONSTRAINT grp2dst_pkey PRIMARY KEY (groups_id, rules_id);


--
-- Name: grp2src grp2src_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.grp2src
    ADD CONSTRAINT grp2src_pkey PRIMARY KEY (groups_id, rules_id);


--
-- Name: users idx_users_name; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT idx_users_name UNIQUE (name);


--
-- Name: netgroups netgroups_name_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netgroups
    ADD CONSTRAINT netgroups_name_key UNIQUE (name);


--
-- Name: netgroups netgroups_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netgroups
    ADD CONSTRAINT netgroups_pkey PRIMARY KEY (id);


--
-- Name: netgrp2dst netgrp2dst_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netgrp2dst
    ADD CONSTRAINT netgrp2dst_pkey PRIMARY KEY (netgroups_id, rules_id);


--
-- Name: netgrp2src netgrp2src_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netgrp2src
    ADD CONSTRAINT netgrp2src_pkey PRIMARY KEY (netgroups_id, rules_id);


--
-- Name: netres2dst netres2dst_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netres2dst
    ADD CONSTRAINT netres2dst_pkey PRIMARY KEY (netresources_id, rules_id);


--
-- Name: netres2src netres2src_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netres2src
    ADD CONSTRAINT netres2src_pkey PRIMARY KEY (netresources_id, rules_id);


--
-- Name: netresources netresources_name_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netresources
    ADD CONSTRAINT netresources_name_key UNIQUE (name);


--
-- Name: netresources netresources_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netresources
    ADD CONSTRAINT netresources_pkey PRIMARY KEY (id);


--
-- Name: res2dst res2dst_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.res2dst
    ADD CONSTRAINT res2dst_pkey PRIMARY KEY (resources_id, rules_id);


--
-- Name: res2src res2src_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.res2src
    ADD CONSTRAINT res2src_pkey PRIMARY KEY (rules_id, resources_id);


--
-- Name: res2tags res2tags_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.res2tags
    ADD CONSTRAINT res2tags_pkey PRIMARY KEY (resources_id, tags_id);


--
-- Name: resources resources_name_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.resources
    ADD CONSTRAINT resources_name_key UNIQUE (name);


--
-- Name: resources resources_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.resources
    ADD CONSTRAINT resources_pkey PRIMARY KEY (id);


--
-- Name: rules rules_name_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.rules
    ADD CONSTRAINT rules_name_key UNIQUE (name);


--
-- Name: rules rules_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.rules
    ADD CONSTRAINT rules_pkey PRIMARY KEY (id);


--
-- Name: tags2dst tags2dst_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.tags2dst
    ADD CONSTRAINT tags2dst_pkey PRIMARY KEY (tags_id, rules_id);


--
-- Name: tags2src tags2src_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.tags2src
    ADD CONSTRAINT tags2src_pkey PRIMARY KEY (rules_id, tags_id);


--
-- Name: tags tags_name_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.tags
    ADD CONSTRAINT tags_name_key UNIQUE (name);


--
-- Name: tags tags_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.tags
    ADD CONSTRAINT tags_pkey PRIMARY KEY (id);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: idx_groups_deleted_at; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_groups_deleted_at ON public.groups USING btree (deleted_at);


--
-- Name: idx_name; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX idx_name ON public.users USING btree (name);


--
-- Name: idx_netgroups_deleted_at; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_netgroups_deleted_at ON public.netgroups USING btree (deleted_at);


--
-- Name: idx_netresources_deleted_at; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_netresources_deleted_at ON public.netresources USING btree (deleted_at);


--
-- Name: idx_netresources_netgroup_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_netresources_netgroup_id ON public.netresources USING btree (netgroup_id);


--
-- Name: idx_resources_deleted_at; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_resources_deleted_at ON public.resources USING btree (deleted_at);


--
-- Name: idx_resources_group_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_resources_group_id ON public.resources USING btree (group_id);


--
-- Name: idx_rules_deleted_at; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_rules_deleted_at ON public.rules USING btree (deleted_at);


--
-- Name: idx_tags_deleted_at; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_tags_deleted_at ON public.tags USING btree (deleted_at);


--
-- Name: idx_users_deleted_at; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_users_deleted_at ON public.users USING btree (deleted_at);


--
-- Name: grp2dst fk_grp2dst_groups; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.grp2dst
    ADD CONSTRAINT fk_grp2dst_groups FOREIGN KEY (groups_id) REFERENCES public.groups(id);


--
-- Name: grp2dst fk_grp2dst_rules; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.grp2dst
    ADD CONSTRAINT fk_grp2dst_rules FOREIGN KEY (rules_id) REFERENCES public.rules(id);


--
-- Name: grp2src fk_grp2src_groups; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.grp2src
    ADD CONSTRAINT fk_grp2src_groups FOREIGN KEY (groups_id) REFERENCES public.groups(id);


--
-- Name: grp2src fk_grp2src_rules; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.grp2src
    ADD CONSTRAINT fk_grp2src_rules FOREIGN KEY (rules_id) REFERENCES public.rules(id);


--
-- Name: netgrp2dst fk_netgrp2dst_netgroups; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netgrp2dst
    ADD CONSTRAINT fk_netgrp2dst_netgroups FOREIGN KEY (netgroups_id) REFERENCES public.netgroups(id);


--
-- Name: netgrp2dst fk_netgrp2dst_rules; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netgrp2dst
    ADD CONSTRAINT fk_netgrp2dst_rules FOREIGN KEY (rules_id) REFERENCES public.rules(id);


--
-- Name: netgrp2src fk_netgrp2src_netgroups; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netgrp2src
    ADD CONSTRAINT fk_netgrp2src_netgroups FOREIGN KEY (netgroups_id) REFERENCES public.netgroups(id);


--
-- Name: netgrp2src fk_netgrp2src_rules; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netgrp2src
    ADD CONSTRAINT fk_netgrp2src_rules FOREIGN KEY (rules_id) REFERENCES public.rules(id);


--
-- Name: netres2dst fk_netres2dst_netresources; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netres2dst
    ADD CONSTRAINT fk_netres2dst_netresources FOREIGN KEY (netresources_id) REFERENCES public.netresources(id);


--
-- Name: netres2dst fk_netres2dst_rules; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netres2dst
    ADD CONSTRAINT fk_netres2dst_rules FOREIGN KEY (rules_id) REFERENCES public.rules(id);


--
-- Name: netres2src fk_netres2src_netresources; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netres2src
    ADD CONSTRAINT fk_netres2src_netresources FOREIGN KEY (netresources_id) REFERENCES public.netresources(id);


--
-- Name: netres2src fk_netres2src_rules; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netres2src
    ADD CONSTRAINT fk_netres2src_rules FOREIGN KEY (rules_id) REFERENCES public.rules(id);


--
-- Name: netresources fk_netresources_netgroup; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netresources
    ADD CONSTRAINT fk_netresources_netgroup FOREIGN KEY (netgroup_id) REFERENCES public.netgroups(id);


--
-- Name: res2dst fk_res2dst_resources; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.res2dst
    ADD CONSTRAINT fk_res2dst_resources FOREIGN KEY (resources_id) REFERENCES public.resources(id);


--
-- Name: res2dst fk_res2dst_rules; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.res2dst
    ADD CONSTRAINT fk_res2dst_rules FOREIGN KEY (rules_id) REFERENCES public.rules(id);


--
-- Name: res2src fk_res2src_resources; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.res2src
    ADD CONSTRAINT fk_res2src_resources FOREIGN KEY (resources_id) REFERENCES public.resources(id);


--
-- Name: res2src fk_res2src_rules; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.res2src
    ADD CONSTRAINT fk_res2src_rules FOREIGN KEY (rules_id) REFERENCES public.rules(id);


--
-- Name: res2tags fk_res2tags_resources; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.res2tags
    ADD CONSTRAINT fk_res2tags_resources FOREIGN KEY (resources_id) REFERENCES public.resources(id);


--
-- Name: res2tags fk_res2tags_tags; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.res2tags
    ADD CONSTRAINT fk_res2tags_tags FOREIGN KEY (tags_id) REFERENCES public.tags(id);


--
-- Name: resources fk_resources_group; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.resources
    ADD CONSTRAINT fk_resources_group FOREIGN KEY (group_id) REFERENCES public.groups(id);


--
-- Name: tags2dst fk_tags2dst_rules; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.tags2dst
    ADD CONSTRAINT fk_tags2dst_rules FOREIGN KEY (rules_id) REFERENCES public.rules(id);


--
-- Name: tags2dst fk_tags2dst_tags; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.tags2dst
    ADD CONSTRAINT fk_tags2dst_tags FOREIGN KEY (tags_id) REFERENCES public.tags(id);


--
-- Name: tags2src fk_tags2src_rules; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.tags2src
    ADD CONSTRAINT fk_tags2src_rules FOREIGN KEY (rules_id) REFERENCES public.rules(id);


--
-- Name: tags2src fk_tags2src_tags; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.tags2src
    ADD CONSTRAINT fk_tags2src_tags FOREIGN KEY (tags_id) REFERENCES public.tags(id);


--
-- PostgreSQL database dump complete
--

--
-- PostgreSQL database cluster dump complete
--

