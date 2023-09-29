all: prepare run tests cleanup

prepare:
	echo "prepare"

run:
	go run ./main.go &

tests:
	echo "SLEEP 10"
	sleep 10
	hurl ./tests/hurl/* --test

cleanup:
	killall go