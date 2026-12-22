#!/usr/bin/env bash
# Test unlisted parents end to end on a private validator with Devnet's DBC
# program. Nothing is sent to Devnet.
set -euo pipefail
cd "$(dirname "$0")/.."
source=${SOLANA_RPC_URL:-https://api.devnet.solana.com}
work=$(mktemp -d)
# A cloned cp-amm does not load on a fresh ledger, so use the build that
# dbc-go's local tests pin.
revision=a13081cb03131fc12a36eb6c4ebd04235ca5824b
curl -fsSL --retry 2 --max-time 90 -o "$work/cp_amm.so" \
  "https://raw.githubusercontent.com/MeteoraAg/dynamic-bonding-curve-sdk/$revision/packages/dynamic-bonding-curve/tests/fixtures/cp_amm.so"
echo "586ed1f98c38db6cc4f3f03382575a2ae82671c0532a29aeddd8aa77c56924c9  $work/cp_amm.so" | shasum -a 256 -c -
solana-test-validator --ledger "$work/ledger" --reset --quiet \
  --bind-address 127.0.0.1 --rpc-port 18999 --faucet-port 19900 --ticks-per-slot 8 --url "$source" \
  --clone-upgradeable-program dbcij3LWUppWqq96dh6gJWwBifmcGfLSB5D4DuSMaqN \
  --bpf-program cpamdpZCGKUy5JxQXB4dcpGPiikHawvSWAd6mEn1sGG "$work/cp_amm.so" \
  --clone-upgradeable-program metaqbxxUerdq28cj1RbAWkYQm3ybzjb6a8bt518x1s \
  --clone 7F6dnUcRuyM2TwR8myT1dYypFXpPSxqwKNSFNkxyNESd >"$work/log" 2>&1 </dev/null &
validator=$!
trap 'kill "$validator" 2>/dev/null || true; wait "$validator" 2>/dev/null || true; rm -rf "$work"' EXIT
for i in $(seq 1 60); do
  curl -sf -m 2 http://127.0.0.1:18999/health >/dev/null && break
  if ! kill -0 "$validator" 2>/dev/null || [[ $i == 60 ]]; then
    echo "validator did not start" >&2
    sed "s#$source#<rpc>#g" "$work/log" | tail -5 >&2
    exit 1
  fi
  sleep 1
done
CANON_LOCAL_RPC=http://127.0.0.1:18999 GOWORK=off go test ./internal/launch -run '^TestAnyParentLocal$' -count=1 -v
