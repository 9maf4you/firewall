all: prepare test

prepare:
	echo "prepare"

lc:
	hurl tests/hurl/rules_lifecycly.hurl --test

bsperm:
	hurl tests/hurl/bootstrap_permission.hurl --test

test:
	hurl tests/hurl/rules.hurl --test
	hurl tests/hurl/access.hurl --test

db:
	rm -fr test.db || true
	cat ./tests/init.sql | sqlite3 test.db

cleanup:
	rm -fr test.db || true