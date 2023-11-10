#!/usr/bin/env bash
echo "I't will ask for a database password several times"
pg_dumpall -h localhost -p 5432 -U postgres -c --inserts  -f ./schema.sql #schema only
pg_dumpall -h localhost -p 5432 -U postgres -a --inserts  -f ./content.sql #data only