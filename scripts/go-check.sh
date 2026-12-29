#!/bin/sh
set -eu

operation=${1:?Нужно имя проверки}

case "$operation" in
    lint)
        lint=${2:?Missing golangci-lint path}
        "$lint" config verify -c .golangci.yml
        ;;
    diagnose)
        lint=${2:?Missing golangci-lint path}
        "$lint" config verify -c .golangci-diagnostics.yml
        ;;
    test|build|vulnerabilities) ;;
    *) printf 'Неизвестная проверка: %s\n' "$operation" >&2; exit 1 ;;
esac

packages=$(go list ./...)
if [ -z "$packages" ]; then
    printf 'Проверка %s отложена: Go-пакетов ещё нет\n' "$operation"
    exit 0
fi

case "$operation" in
    lint) "$lint" run -c .golangci.yml ./... ;;
    diagnose) "$lint" run -c .golangci-diagnostics.yml --issues-exit-code 42 ./... ;;
    test)
        mkdir -p .reports
        set +e
        go test -json -race -shuffle=on -count=1 -covermode=atomic -coverpkg=./... -coverprofile=.reports/coverage.out ./... > .reports/tests.json
        status=$?
        set -e
        passed=$(awk '/"Action":"pass"/ && /"Test":"[^"]+"/ {count++} END {print count+0}' .reports/tests.json)
        printf 'Успешных тестовых событий: %s; отчёт: .reports/tests.json\n' "$passed"
        if [ "$status" -ne 0 ]; then
            printf 'Запуск Go-тестов завершился с кодом %s\n' "$status" >&2
            cat .reports/tests.json >&2 || printf 'Не удалось прочитать отчёт Go-тестов\n' >&2
            exit "$status"
        fi
        if [ "$passed" -eq 0 ]; then
            printf 'Go-пакеты есть, но ни один тест не завершился успешно\n' >&2
            exit 1
        fi
        go tool cover -func=.reports/coverage.out
        ;;
    build)
        go build -mod=readonly -o /dev/null ./...
        ;;
    vulnerabilities)
        vuln=${2:?Missing govulncheck path}
        "$vuln" ./...
        ;;
esac
