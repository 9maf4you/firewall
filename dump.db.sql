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
-- Name: netgrp2src; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.netgrp2src (
    netgrp_id integer,
    src_id integer
);


ALTER TABLE public.netgrp2src OWNER TO postgres;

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
    group_id integer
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
-- Data for Name: groups; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.groups (id, name) FROM stdin;
1	src1
2	src2
3	dst3
4	search-engines
\.


--
-- Data for Name: grp2dst; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.grp2dst (grp_id, dst_id) FROM stdin;
3	1
\.


--
-- Data for Name: grp2src; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.grp2src (grp_id, src_id) FROM stdin;
1	1
2	1
\.


--
-- Data for Name: netgroups; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.netgroups (id, name) FROM stdin;
\.


--
-- Data for Name: netgrp2src; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.netgrp2src (netgrp_id, src_id) FROM stdin;
\.


--
-- Data for Name: netresources; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.netresources (id, name, netgroup_id) FROM stdin;
1	10.10.10.10/24	\N
2	10.10.0.0/8	\N
3	10.10.10.10	\N
\.


--
-- Data for Name: res2src; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.res2src (res_id, src_id) FROM stdin;
\.


--
-- Data for Name: resources; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.resources (id, name, group_id) FROM stdin;
1	name1	\N
2	name2	\N
3	name3	1
4	google.com	\N
5	yandex.ru	\N
\.


--
-- Data for Name: rules; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.rules (id, name) FROM stdin;
1	rule1
\.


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
-- Name: netgrp2src groups_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netgrp2src
    ADD CONSTRAINT groups_fk FOREIGN KEY (netgrp_id) REFERENCES public.netgroups(id);


--
-- Name: netresources netresources_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netresources
    ADD CONSTRAINT netresources_fk FOREIGN KEY (netgroup_id) REFERENCES public.netgroups(id);


--
-- Name: resources resources_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.resources
    ADD CONSTRAINT resources_fk FOREIGN KEY (group_id) REFERENCES public.groups(id);


--
-- Name: res2src resources_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.res2src
    ADD CONSTRAINT resources_fk FOREIGN KEY (res_id) REFERENCES public.resources(id);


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
-- Name: netgrp2src rules_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.netgrp2src
    ADD CONSTRAINT rules_fk FOREIGN KEY (src_id) REFERENCES public.rules(id);


--
-- Name: res2src rules_fk; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.res2src
    ADD CONSTRAINT rules_fk FOREIGN KEY (src_id) REFERENCES public.rules(id);


--
-- PostgreSQL database dump complete
--

