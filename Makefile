all: lc test  kill clean


build:
	go build -o yaf

#Run a docker for e2e tests
dbspin:
	/usr/bin/docker run --name testdb -e POSTGRES_PASSWORD=postgres -e POSTGRES_USER=postgres -p 7654:5432 -d postgres:13.1-alpine
	sleep 3

run: dbspin build
	YAF_JWT_SECRET=secret ./yaf &
	sleep 3

runfg:
	YAF_JWT_SECRET=secret YAF_DB_PORT=5432 YAF_DB_PASSWORD=12345 go run main.go


kill:
	kill -9 `pgrep yaf` || rm ./yaf || true


lc: kill clean
	#@$(MAKE) run
	#@$(MAKE) bsperm
	#hurl tests/hurl/rules_lifecycly.hurl -v --test
	#@$(MAKE) kill
	#@$(MAKE) clean



bsperm:
	#hurl tests/hurl/bootstrap_permission.hurl --test


bsrule:
	#hurl tests/hurl/bootstrap_rule.hurl --test


test: kill clean
	@$(MAKE) run
	@$(MAKE) bsperm
	@$(MAKE) bsrule
	#hurl tests/hurl/rules.hurl --test
	#hurl tests/hurl/access.hurl --test
	hurl tests/hurl/namespaces.hurl --test
	hurl tests/hurl/groups.hurl --test
	hurl tests/hurl/resources.hurl --test
	hurl tests/hurl/netgroups.hurl --test
	hurl tests/hurl/netresources.hurl --test
	hurl tests/hurl/tags.hurl --test
	hurl tests/hurl/rules.hurl --test
	@$(MAKE) kill
	@$(MAKE) clean
	@$(MAKE) allgood


clean:
	rm ./yaf > /dev/null || true
	/usr/bin/docker stop testdb > /dev/null || true
	/usr/bin/docker rm testdb > /dev/null || true


#Removes old dev db and creates a new one
dbnew: kill
	/usr/bin/docker stop yafdef > /dev/null || true
	/usr/bin/docker rm yafdef > /dev/null || true
	/usr/bin/docker run --name yafdef -e POSTGRES_PASSWORD=12345 -e POSTGRES_USER=postgres -p 5432:5432 -d postgres:12

dbbackup:
	pg_dumpall -h localhost -p 5432 -U postgres -c --inserts  -f misc/database/schema.sql #schema only
	pg_dumpall -h localhost -p 5432 -U postgres -a --inserts  -f misc/database/content.sql #data only

#Starts the dev db
dbup:
	/usr/bin/docker start yafdef

dbexec:
	pgcli -h localhost -p 5432 -U postgres

allgood:
	@echo "\033[0;32m ======== ALL GOOD ======== \033[0m"
	@exit 0