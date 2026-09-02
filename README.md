> Looking to hire me? Check out my [introduction](https://github.com/romandmitri/introduction) repository for a curated list!

---

# nerk

NERK is a neural network built completely from scratch using Go. It achieves **98.2%** accuracy on `MINST` dataset using only **4K** weights and ~ **12m** of
training. I am very proud of this.

<img src="docs/images/network-training.jpg" alt="Network layer structure and training output/logs.">

---

## Version `v0.2.1`

## Development (aka `local` environment)

```
make local-boot
```

## Deployment (aka `server` environment)

First, setup `SSL Certificates` (see below) then boot...

``
make server-boot
``

### SSL Certificates

Certificates should be generated (and auto-renewed) via `certbot` (available as `snap` on ubuntu).

```
sudo snap install certbot --classic
sudo certbot certonly 
```

* Certificates will appear in `/etc/letsencrypt/live/...` folder.
* Certificates should auto-renew, but we'll see...
* Certificates are then mounted into `nerk-proxy` service.

## Migrate Files/Database from Server to Local

### Database dump (at server)

```
ssh roman@192.168.1.201
cd /src/romandmitri/nerk
make nerk-database-local-dump file=db-prod.sql
```

```
ssh roman@192.168.1.201 "(cd /src/romandmitri/nerk && make nerk-database-local-dump file=db-prod.sql)"
```

Then copy to `local` machine by calling from `local` machine...

```
scp roman@192.168.1.201:/src/romandmitri/nerk/services/nerk-database/tmp/db-prod.sql \
                        /src/romandmitri/nerk/services/nerk-database/tmp/db-prod.sql
```

Copy the files...

```
scp -rp roman@192.168.1.201:/src/romandmitri/nerk/services/nerk-core/data \
                            /src/romandmitri/nerk/services/nerk-core
```

## Restore the dump (at local)

```
make nerk-database-local-restore file=db-prod.sql
```

Then run migrations to bring data to current schema...

```
make nerk-database-migrate-local-migrate
```
