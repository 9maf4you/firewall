--
-- PostgreSQL database cluster dump
--

SET default_transaction_read_only = off;

SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;

--
-- Databases
--

--
-- Database "template1" dump
--

\connect template1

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

--
-- PostgreSQL database dump complete
--

--
-- Database "postgres" dump
--

\connect postgres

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

--
-- Data for Name: groups; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.groups VALUES (1, 'search-engines');
INSERT INTO public.groups VALUES (2, 'vsc');
INSERT INTO public.groups VALUES (3, 'fronetnd');


--
-- Data for Name: rules; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.rules VALUES (1, 'rule1');
INSERT INTO public.rules VALUES (2, 'rule2');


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
-- Data for Name: netresources; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.netresources VALUES (1, '10.10.10.10/24', NULL);
INSERT INTO public.netresources VALUES (2, '10.10.0.0/8', NULL);
INSERT INTO public.netresources VALUES (3, '10.10.10.10', 1);
INSERT INTO public.netresources VALUES (4, '140.82.121.4', 1);
INSERT INTO public.netresources VALUES (5, '140.82.0.0/8', 1);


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
-- Data for Name: tags; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.tags VALUES (1, 'runet');
INSERT INTO public.tags VALUES (2, 'usa');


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
-- Data for Name: res2dst; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.res2dst VALUES (5, 2);


--
-- Data for Name: res2src; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.res2src VALUES (1, 1);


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
-- PostgreSQL database dump complete
--

--
-- PostgreSQL database cluster dump complete
--

