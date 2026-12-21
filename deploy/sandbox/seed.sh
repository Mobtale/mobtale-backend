#!/usr/bin/env bash
# Seeds the hosted sandbox for the demo partner page: a brand, a publisher
# with a web app, one placement and a sandbox API secret, and a funded,
# approved Video Poll campaign on that placement. Writes the secret and the
# placement to .env as DEMO_API_SECRET and DEMO_PLACEMENT_ID. Run it from this
# folder once the stack is up and the video is in ./media:
#   VIDEO_SECONDS=15 ./seed.sh
# Each run makes a new set, so it is safe to run again; the demo then uses the
# newest one.
set -euo pipefail
cd "$(dirname "$0")"

env_value() { grep -E "^$1=" .env | tail -n 1 | cut -d= -f2-; }

domain="$(env_value SANDBOX_DOMAIN)"
admin_token="$(env_value MOBTALE_ADMIN_TOKEN)"
api_url="${API_URL:-https://api.${domain}}"
video_url="${VIDEO_URL:-https://demo.${domain}/media/ad.mp4}"
thumbnail_url="${THUMBNAIL_URL:-https://demo.${domain}/media/ad.jpg}"
video_seconds="${VIDEO_SECONDS:?set VIDEO_SECONDS to the video length in whole seconds}"
campaign_days="${CAMPAIGN_DAYS:-30}"
fund_paise="${FUND_PAISE:-100000}"
price_paise="${PRICE_PAISE:-1000}"
reward_credits="${REWARD_CREDITS:-5}"
run_id="$(date -u +%Y%m%d%H%M%S)"

if [[ -z "$domain" || -z "$admin_token" ]]; then
  echo "Set SANDBOX_DOMAIN and MOBTALE_ADMIN_TOKEN in .env first." >&2
  exit 1
fi
command -v jq >/dev/null || { echo "Install jq first (sudo apt install -y jq)." >&2; exit 1; }

for media_url in "$video_url" "$thumbnail_url"; do
  if ! curl -fsS -r 0-0 -o /dev/null "$media_url"; then
    echo "Can't load $media_url. Put the video and thumbnail in ./media (ad.mp4, ad.jpg)," >&2
    echo "or set VIDEO_URL and THUMBNAIL_URL to https addresses." >&2
    exit 1
  fi
done

admin() {
  local method="$1" path="$2" body="${3:-}"
  local args=(-fsS -X "$method" "$api_url$path" -H "Authorization: Bearer $admin_token")
  if [[ -n "$body" ]]; then args+=(-H "Content-Type: application/json" --data "$body"); fi
  curl "${args[@]}"
}

brand_id="$(admin POST /v1/admin/brands "$(jq -n --arg name "Sandbox brand $run_id" '{name: $name}')" | jq -r .brandId)"
publisher_id="$(admin POST /v1/admin/publishers "$(jq -n --arg name "Sandbox publisher $run_id" '{name: $name}')" | jq -r .publisherId)"
app_id="$(admin POST "/v1/admin/publishers/$publisher_id/apps" '{"name":"Demo web app","platform":"web"}' | jq -r .appId)"
placement_id="$(admin POST "/v1/admin/apps/$app_id/placements" '{"name":"Rewards wall","gigTypes":["video_poll"]}' | jq -r .placementId)"
secret="$(admin POST "/v1/admin/apps/$app_id/api-credentials" '{"environment":"sandbox"}' | jq -r .secret)"

starts_at="$(date -u -d '-1 minute' +%Y-%m-%dT%H:%M:%SZ)"
ends_at="$(date -u -d "+$campaign_days days" +%Y-%m-%dT%H:%M:%SZ)"
campaign_body="$(jq -n \
  --arg brandId "$brand_id" --arg name "Sandbox poll $run_id" --arg placementId "$placement_id" \
  --arg startsAt "$starts_at" --arg endsAt "$ends_at" \
  --arg videoUrl "$video_url" --arg thumbnailUrl "$thumbnail_url" \
  --argjson pricePaise "$price_paise" --argjson rewardCredits "$reward_credits" \
  --argjson durationMs "$((video_seconds * 1000))" \
  '{brandId: $brandId, name: $name, gigType: "video_poll", pricePaise: $pricePaise,
    rewardCredits: $rewardCredits, startsAt: $startsAt, endsAt: $endsAt,
    placementIds: [$placementId],
    creative: {durationMs: $durationMs, thumbnailUrl: $thumbnailUrl,
               renditions: [{heightPx: 480, url: $videoUrl}]},
    poll: {question: "Would you try it?", options: ["Yes", "Maybe", "No"]}}')"
campaign_id="$(admin POST /v1/admin/campaigns "$campaign_body" | jq -r .campaignId)"
admin POST "/v1/admin/campaigns/$campaign_id/fund" \
  "$(jq -n --argjson amountPaise "$fund_paise" --arg key "sandbox-seed-$run_id" '{amountPaise: $amountPaise, idempotencyKey: $key}')" >/dev/null
admin POST "/v1/admin/campaigns/$campaign_id/approve" >/dev/null

set_env_value() {
  local key="$1" value="$2"
  if grep -qE "^$key=" .env; then
    sed -i "s|^$key=.*|$key=$value|" .env
  else
    printf '%s=%s\n' "$key" "$value" >>.env
  fi
}
set_env_value DEMO_API_SECRET "$secret"
set_env_value DEMO_PLACEMENT_ID "$placement_id"

echo "Seeded run $run_id: brand $brand_id, publisher $publisher_id, app $app_id,"
echo "placement $placement_id, campaign $campaign_id (ends $ends_at)."
echo "Wrote DEMO_API_SECRET and DEMO_PLACEMENT_ID to .env. Start or restart the demo page:"
echo "  docker compose --profile demo up -d demo"
