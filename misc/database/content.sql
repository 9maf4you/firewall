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

INSERT INTO public.groups VALUES (1, NULL, NULL, NULL, 'search-engines');
INSERT INTO public.groups VALUES (2, NULL, NULL, NULL, 'vsc');
INSERT INTO public.groups VALUES (3, NULL, NULL, NULL, 'fronetnd');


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
-- Data for Name: netresources; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.netresources VALUES (1, NULL, NULL, NULL, '10.10.10.10/24', NULL);
INSERT INTO public.netresources VALUES (2, NULL, NULL, NULL, '10.10.0.0/8', NULL);
INSERT INTO public.netresources VALUES (3, NULL, NULL, NULL, '10.10.10.10', 1);
INSERT INTO public.netresources VALUES (4, NULL, NULL, NULL, '140.82.121.4', 1);
INSERT INTO public.netresources VALUES (5, NULL, NULL, NULL, '140.82.0.0/8', 1);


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
-- Data for Name: resources; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.resources VALUES (2, NULL, NULL, NULL, 'yandex.ru', NULL);
INSERT INTO public.resources VALUES (3, NULL, NULL, NULL, 'bing.com', NULL);
INSERT INTO public.resources VALUES (4, NULL, NULL, NULL, 'cloudflare.com', NULL);
INSERT INTO public.resources VALUES (5, NULL, NULL, NULL, 'github.com', 2);
INSERT INTO public.resources VALUES (6, NULL, NULL, NULL, 'gitlab.com', 2);
INSERT INTO public.resources VALUES (1, NULL, '2023-12-07 21:07:21.780304+00', NULL, 'google.com', NULL);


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
-- Data for Name: tags; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.tags VALUES (1, NULL, NULL, NULL, 'runet');
INSERT INTO public.tags VALUES (2, NULL, NULL, NULL, 'usa');


--
-- Data for Name: res2tags; Type: TABLE DATA; Schema: public; Owner: postgres
--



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
-- PostgreSQL database dump complete
--

--
-- PostgreSQL database cluster dump complete
--

