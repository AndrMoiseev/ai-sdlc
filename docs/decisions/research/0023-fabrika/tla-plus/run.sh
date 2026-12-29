#!/usr/bin/env bash
# Research example only. Keep TLC output, including counterexamples, outside Git.
set -euo pipefail
src=$(cd "$(dirname "$0")" && pwd)
jar=${1:?Pass the absolute path to tla2tools.jar from release v1.8.0}
[[ $jar = /* && -f $jar ]] || { echo 'Expected an absolute jar path' >&2; exit 1; }
expected=660e7b331afbf57249801377f8352d12d953c838bf94e1dedd6b4c42bc6766c8
actual=$(shasum -a 256 "$jar")
[[ ${actual%% *} = "$expected" ]] || { echo 'Unexpected tla2tools.jar' >&2; exit 1; }

model=${2:-Reservation}
case "$model" in
    Reservation|Transfer) ;;
    *) echo 'Expected Reservation or Transfer' >&2; exit 1 ;;
esac
out=$(mktemp -d /tmp/sdd-tlc.XXXXXXXX)
printf 'TLC output in %s\n' "$out" >&2
cp "$src/$model.tla" "$src/$model.cfg" "$out/"
cd "$out"
java -version >java.log 2>&1
shasum -a 256 "$model.tla" "$model.cfg" "$jar" >inputs.sha256

check_case() {
    local name=$1 substitution=$2 expected_rc=$3 pattern=$4 rc=0
    sed "$substitution" "$model.cfg" >"$name.cfg"
    if [[ $name != Base ]] && cmp -s "$model.cfg" "$name.cfg"; then
        echo "Missing configuration change for $name" >&2
        exit 1
    fi
    if [[ $name = Small ]]; then
        grep -Fq 'Keys = {"A1", "B1"}' "$name.cfg"
        grep -Fq 'Mode = "ByCustomer"' "$name.cfg"
    fi
    java -Djava.io.tmpdir="$out" -Duser.home="$out" -XX:-UsePerfData \
        -Xmx256m -XX:+UseParallelGC -cp "$jar" tlc2.TLC \
        -noGenerateSpecTE -workers 1 -fp 0 -seed 1 -dumpTrace json "$name.json" \
        -config "$name.cfg" "$model.tla" \
        >"$name.log" 2>&1 || rc=$?
    if [[ $rc != "$expected_rc" ]] || ! grep -Eq "$pattern" "$name.log" ||
       { [[ $rc != 0 ]] && { [[ ! -s $name.json ]] || ! grep -q '^State 2: ' "$name.log"; }; } ||
       { [[ $rc = 0 ]] && ! grep -q 'distinct states found, 0 states left on queue\.' "$name.log"; }; then
        echo "Unexpected result from $name (exit $rc)" >&2
        tail -40 "$name.log" >&2
        exit 1
    fi
    printf '%s exit=%s ' "$name" "$rc" >&2
    grep -m1 -E "$pattern" "$name.log" >&2
}

ok='^Model checking completed\. No error has been found\.$'
check_case Base '' 0 "$ok"
if [[ $model = Reservation ]]; then
    # Two different customers cannot expose the wrong key for one customer.
    check_case Small 's/, "A2"//;s/Normal/ByCustomer/' 0 "$ok"
    check_case Contention 's/ExpiryFinal/ExpiryFinal NoContention/' 12 '^Error: Invariant NoContention is violated\.$'
    check_case Second 's/ExpiryFinal/ExpiryFinal NoSecondHold/' 12 '^Error: Invariant NoSecondHold is violated\.$'
    check_case Sale 's/ExpiryFinal/ExpiryFinal NoSale/' 12 '^Error: Invariant NoSale is violated\.$'
    check_case NoRecheck 's/Normal/NoRecheck/' 12 '^Error: Invariant Capacity is violated\.$'
    check_case ByCustomer 's/Normal/ByCustomer/' 12 '^Error: Invariant ExactConfirmation is violated\.$'
    check_case ForgetKey 's/Normal/ForgetKey/' 12 '^Error: Invariant ExpiryFinal is violated\.$'
    check_case NoFair 's/SPECIFICATION Spec/SPECIFICATION WithoutExpiryFairness/' 13 '^Error: Temporal property Settles was violated\.$'
else
    check_case More 's/MaxCrashes = 2/MaxCrashes = 8/' 0 "$ok"
    # Reachability probes invert the claim so that TLC must exhibit the state.
    check_case Rival 's/ValidConflict/ValidConflict NoContestedBase/' 12 '^Error: Invariant NoContestedBase is violated\.$'
    check_case Descendant 's/ValidConflict/ValidConflict NoRetryOnDescendant/' 12 '^Error: Invariant NoRetryOnDescendant is violated\.$'
    # Three broken algorithms. The properties stay unchanged.
    check_case NoCAS 's/"Normal"/"NoCAS"/' 12 '^Error: Invariant KeepOther is violated\.$'
    check_case AnyTip 's/"Normal"/"AnyTip"/' 12 '^Error: Invariant SoundRecord is violated\.$'
    check_case TipOnly 's/"Normal"/"TipOnly"/' 13 '^Error: Temporal property FinishPublished was violated\.$'
    # Two changes to assumptions, not to the implementation.
    check_case Reset 's/AllowReset = FALSE/AllowReset = TRUE/' 12 '^Error: Invariant AtMostOnce is violated\.$'
    check_case NoFair 's/SPECIFICATION Spec/SPECIFICATION WithoutFairness/' 13 '^Error: Temporal propert(y|ies) (FinishPublished and )?Resolve (was|were) violated\.$'
fi
printf '{"model":"%s","matched":true,"output":"%s"}\n' "$model" "$out"
