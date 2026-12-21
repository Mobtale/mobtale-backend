# Hosted sandbox

Runs the whole of Mobtale on one small Linux machine so a phone can play a gig
over the internet: Postgres, the API and worker, the dashboard, the hosted Gig
UI, and the web sample as a demo partner page, with Caddy in front giving each
host an https certificate from Let's Encrypt.

| Host                          | What it serves                                   |
| ----------------------------- | ------------------------------------------------ |
| `api.<SANDBOX_DOMAIN>`        | The API (`/readyz` answers when it is up)        |
| `dashboard.<SANDBOX_DOMAIN>`  | The dashboard                                    |
| `gigs.<SANDBOX_DOMAIN>`       | The hosted Gig UI the SDK frames                 |
| `demo.<SANDBOX_DOMAIN>`       | The demo partner page; open it on a phone        |

`MOBTALE_ENV` is `sandbox` and the seed issues sandbox API secrets only. Keep
real partners and real money on a separate production setup.

## What it needs

- A Linux machine with 2 GB of memory (Ubuntu 24.04), ports 80 and 443 open,
  and a fixed public IP. Images build on the machine, so add 2 GB of swap.
- A domain you control, with four DNS A records (`api`, `dashboard`, `gigs`,
  `demo` under `SANDBOX_DOMAIN`) pointing at that IP. With
  `SANDBOX_DOMAIN=dev.mobtale.com` the hosts match the SDK's built-in sandbox
  addresses.
- Read access to the three private repos on the machine, for example a
  fine-grained GitHub token with read-only Contents on them.
- A short MP4 (480p is enough) and a JPG thumbnail for the demo campaign.

## Set up

```bash
# On the machine
sudo apt update && sudo apt install -y docker.io docker-compose-v2 git jq
sudo usermod -aG docker "$USER"   # then log out and back in
sudo fallocate -l 2G /swapfile && sudo chmod 600 /swapfile && sudo mkswap /swapfile && sudo swapon /swapfile
echo '/swapfile none swap sw 0 0' | sudo tee -a /etc/fstab

mkdir -p ~/mobtale && cd ~/mobtale
git clone https://github.com/Mobtale/mobtale-backend
git clone https://github.com/Mobtale/mobtale-dashboard
git clone https://github.com/Mobtale/mobtale-sdk

cd mobtale-backend/deploy/sandbox
cp .env.example .env && chmod 600 .env
# Fill in .env: the domain, an email, and each secret with the command next to it.

docker compose up -d --build
curl https://api.<SANDBOX_DOMAIN>/readyz   # {"status":"ready"}
```

The first build takes several minutes. Caddy gets the certificates once the DNS
records point at the machine; `docker compose logs caddy` shows progress.

## Seed the demo and play a gig

```bash
cp ~/ad.mp4 media/ad.mp4 && cp ~/ad.jpg media/ad.jpg
VIDEO_SECONDS=15 ./seed.sh                # the video's length in whole seconds
docker compose --profile demo up -d demo
```

Open `https://demo.<SANDBOX_DOMAIN>` on the phone. The Gig Zone shows the
campaign; watch the video, answer the poll and the page shows the credits.

Sign in to `https://dashboard.<SANDBOX_DOMAIN>` with `MOBTALE_ADMIN_TOKEN`
under "Sign in with a dashboard token" to see the seeded brand, publisher, campaign and
reports, and to invite people with email and password.

## Update

```bash
cd ~/mobtale
git -C mobtale-backend pull && git -C mobtale-dashboard pull && git -C mobtale-sdk pull
cd mobtale-backend/deploy/sandbox && docker compose --profile demo up -d --build
```

The API applies new database migrations when it starts.

## Back up

The database lives in the `mobtale-sandbox_pgdata` volume. Turn on the
provider's automatic machine snapshots, or dump it:

```bash
docker compose exec -T postgres pg_dump -U mobtale mobtale | gzip > ~/mobtale-$(date +%F).sql.gz
```

Keep `.env` somewhere safe too: `MOBTALE_PAYOUT_PROFILE_KEY` opens the stored
payout details, and they can't be read without it.
