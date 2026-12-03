#!/bin/sh
# Publishes every success fixture from the contracts/ the fixtures test generates it into, with the *.graphqls beside
# it, to a throwaway broker, one participant per fixture. Proves the broker accepts what generate writes, then checks
# GraphQL consumers against a subgraph's SDL, ones that can be deployed and ones that cannot. COMPOSE_PROJECT_NAME picks
# the compose project (default go-sdk-e2e).
set -eu

dir=$(cd "$(dirname "$0")" && pwd)
fixtures=$(cd "$dir/../../cmd/go-sdk/testdata/fixtures" && pwd)
project=${COMPOSE_PROJECT_NAME:-go-sdk-e2e}
E2E_WORKSPACE=$(mktemp -d)
export E2E_WORKSPACE

compose() {
  docker compose -p "$project" -f "$dir/compose.yaml" "$@"
}

failed=0
# The down runs even when a step before it fails, like the log on an output pipe that closed (| head).
cleanup() {
  set +e
  if [ "$failed" != 0 ]; then
    compose logs broker >&2
  fi
  compose down -v --remove-orphans
  rm -rf "$E2E_WORKSPACE"
}
trap 'failed=$?; cleanup' EXIT
# dash and busybox ash skip the EXIT trap when a signal kills the shell, PIPE included when the output pipe closes.
trap 'exit 1' HUP INT PIPE TERM

# The fixtures test leaves its copies, generated, in E2E_WORKSPACE.
(cd "$dir/../../cmd/go-sdk" && go test -count=1 -run '^TestGeneratesTheExpectedResult$' ./tests/fixtures)

compose up -d --wait

# docker compose run reads all of a stdin that is not a terminal, such as a script piped to sh.
BIDIREKT_API_KEY=$(compose run --rm -T setup </dev/null)
export BIDIREKT_API_KEY

cli() {
  compose run --rm -T cli "$@" 2>&1 </dev/null
}

# Names the participant of the fixture $1: the fixture name, cut to the broker's 42-character limit with a checksum that keeps it unique.
participant_for() {
  if [ ${#1} -le 42 ]; then
    printf '%s' "$1"
    return
  fi
  head=$(printf '%s' "$1" | cut -c1-31)
  printf '%s-%s' "${head%-}" "$(printf '%s' "$1" | cksum | cut -d' ' -f1)"
}

# Publishes the fixture $1 from its project folder, the one generate wrote contracts/generated.yaml into, with the rest
# of the arguments: contracts/ alone with no file argument, or beside the subgraph's SDL.
publish() {
  generated=$(cd "$E2E_WORKSPACE/$1" && find . -path '*/contracts/generated.yaml')
  generated=${generated%/contracts/generated.yaml}
  folder=$1${generated#.}
  shift
  schemas=$(cd "$E2E_WORKSPACE/$folder" && ls -- *.graphqls 2>/dev/null) || true
  if [ -n "$schemas" ]; then
    # shellcheck disable=SC2086 # one SDL file per line, and no fixture path has a space
    set -- contracts/ $schemas "$@"
  fi
  compose run --rm -T -w "/work/$folder" cli publish "$@" 2>&1 </dev/null
}

published=0
rejected=0
for expected in "$fixtures"/*/expected.yaml; do
  fixture=$(basename "$(dirname "$expected")")
  participant=$(participant_for "$fixture")

  if output=$(cli create-participant "$participant") &&
    output=$(publish "$fixture" --participant "$participant" --version 1); then
    published=$((published + 1))
    echo "ok $fixture"
  else
    rejected=$((rejected + 1))
    echo "FAIL $fixture"
    printf '%s\n' "$output" | sed 's/^/  /'
  fi
done

echo "$published published, $rejected rejected"
[ "$rejected" = 0 ]

provider=graphql-graph-only
if ! output=$(cli create-environment production) ||
  ! output=$(cli create-participant petstore_api) ||
  ! output=$(publish "$provider" --participant petstore_api --version 1) ||
  ! output=$(cli record-deployment petstore_api --version 1 --environment production); then
  echo "FAIL deploy $provider as petstore_api"
  printf '%s\n' "$output" | sed 's/^/  /'
  exit 1
fi

compatible=graphql-consumer-matches-the-graph
compatible_participant=$(participant_for "$compatible")
if ! output=$(cli can-i-deploy "$compatible_participant" --version 1 --environment production); then
  echo "FAIL $compatible cannot be deployed against $provider"
  printf '%s\n' "$output" | sed 's/^/  /'
  exit 1
fi
echo "ok $compatible can be deployed against $provider"

consumer=graphql-consumer
consumer_participant=$(participant_for "$consumer")
if output=$(cli can-i-deploy "$consumer_participant" --version 1 --environment production); then
  echo "FAIL $consumer can be deployed against $provider"
  printf '%s\n' "$output" | sed 's/^/  /'
  exit 1
fi

expected_break="$consumer_participant 1 cannot be deployed to production

petstore_api (1, deployed):
  Pet.name — $consumer_participant doesn't accept null, but petstore_api may provide null (3 places)
    → $consumer_participant: handle null in the code, then mark it nullable
    → petstore_api: stop providing null there
      · mutation adoptPet returns at \"\$.name\"
      · query pet returns at \"\$.name\"
      · query pets returns at \"\$[].name\""
case $output in
  *"$expected_break"*)
    echo "ok $consumer cannot be deployed against $provider"
    ;;
  *)
    echo "FAIL $consumer against $provider: expected the break"
    printf '%s\n' "$expected_break" | sed 's/^/  /'
    echo "got"
    printf '%s\n' "$output" | sed 's/^/  /'
    exit 1
    ;;
esac

typename_consumer=graphql-consumer-typename
typename_participant=$(participant_for "$typename_consumer")
if ! output=$(cli can-i-deploy "$typename_participant" --version 1 --environment production); then
  echo "FAIL $typename_consumer cannot be deployed against $provider"
  printf '%s\n' "$output" | sed 's/^/  /'
  exit 1
fi
echo "ok $typename_consumer can be deployed against $provider"

string_typename_consumer=graphql-consumer-typename-string
string_typename_participant=$(participant_for "$string_typename_consumer")
if ! output=$(cli can-i-deploy "$string_typename_participant" --version 1 --environment production); then
  echo "FAIL $string_typename_consumer cannot be deployed against $provider"
  printf '%s\n' "$output" | sed 's/^/  /'
  exit 1
fi
echo "ok $string_typename_consumer can be deployed against $provider"

joined_consumer=graphql-handlers-read-one-field
joined_participant=$(participant_for "$joined_consumer")
if output=$(cli can-i-deploy "$joined_participant" --version 1 --environment production); then
  echo "FAIL $joined_consumer can be deployed against $provider"
  printf '%s\n' "$output" | sed 's/^/  /'
  exit 1
fi

expected_break="petstore_api (1, deployed):
  PetNickname.nickname — $joined_participant reads it, but petstore_api doesn't provide it
    → $joined_participant: stop reading it
    → petstore_api: provide it
      · query pet returns at \"\$.nickname\""
case $output in
  *"$expected_break"*)
    echo "ok $joined_consumer cannot be deployed against $provider"
    ;;
  *)
    echo "FAIL $joined_consumer against $provider: expected the break"
    printf '%s\n' "$expected_break" | sed 's/^/  /'
    echo "got"
    printf '%s\n' "$output" | sed 's/^/  /'
    exit 1
    ;;
esac

renamed=graphql-graph-renamed-type
if ! output=$(publish "$renamed" --participant petstore_api --version 2) ||
  ! output=$(cli record-deployment petstore_api --version 2 --environment production); then
  echo "FAIL deploy $renamed as petstore_api"
  printf '%s\n' "$output" | sed 's/^/  /'
  exit 1
fi

if output=$(cli can-i-deploy "$typename_participant" --version 1 --environment production); then
  echo "FAIL $typename_consumer can be deployed against $renamed"
  printf '%s\n' "$output" | sed 's/^/  /'
  exit 1
fi

expected_break="petstore_api (2, deployed):
  Pet.__typename — $typename_participant reads \"Pet\", but petstore_api doesn't provide it
    → $typename_participant: stop reading \"Pet\"
    → petstore_api: provide \"Pet\" there
      · query pet returns at \"\$.__typename\" (petstore_api: Animal.__typename)"
case $output in
  *"$expected_break"*)
    echo "ok $typename_consumer cannot be deployed against $renamed"
    ;;
  *)
    echo "FAIL $typename_consumer against $renamed: expected the break"
    printf '%s\n' "$expected_break" | sed 's/^/  /'
    echo "got"
    printf '%s\n' "$output" | sed 's/^/  /'
    exit 1
    ;;
esac

if ! output=$(cli can-i-deploy "$string_typename_participant" --version 1 --environment production); then
  echo "FAIL $string_typename_consumer cannot be deployed against $renamed"
  printf '%s\n' "$output" | sed 's/^/  /'
  exit 1
fi
echo "ok $string_typename_consumer can be deployed against $renamed"
