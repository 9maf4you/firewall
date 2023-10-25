all: lc test  kill clean


build:
	go build -o yaf


run: build
	YAF_JWT_SECRET=secret ./yaf &
	sleep 3

runfg:
	YAF_JWT_SECRET=secret go run main.go


kill:
	kill -9 `pgrep yaf` || rm ./yaf || true


lc: kill clean
	@$(MAKE) run
	@$(MAKE) bsperm
	hurl tests/hurl/rules_lifecycly.hurl -v --test
	@$(MAKE) kill
	@$(MAKE) clean


bsperm:
	hurl tests/hurl/bootstrap_permission.hurl --test


bsrule:
	hurl tests/hurl/bootstrap_rule.hurl --test


test: kill clean
	@$(MAKE) run
	@$(MAKE) bsperm
	@$(MAKE) bsrule
	hurl tests/hurl/rules.hurl --test
	hurl tests/hurl/access.hurl --test
	hurl tests/hurl/datasource.hurl --test
	@$(MAKE) kill
	@$(MAKE) clean
	

db:
	rm -fr test.db || true
	cat ./tests/init.sql | sqlite3 test.db


clean:
	rm -fr test.db || true
	rm ./yaf || true