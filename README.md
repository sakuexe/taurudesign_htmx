# Taurudesign Oy

This is the new and improved Taurudesign website repo. The website used to be
a static page written using AstroJS. We then needed some backend functionality
to make some functionality work smoother.

## Technologies

- [Go](https://go.dev/) - Programming language
- [htmx](https://htmx.org/) - Frontend library
- [Templ](https://templ.guide/) - Templating engine
- [Tailwind](https://tailwindcss.com/) - CSS framework (v4)

## Running locally

If you want the email sending to work, you need to add a `.env.local` file.
In this file there should the following values on their own rows. The `EMAIL_RECIEVERS`
value is a space seperated list of emails that should recieve the mails.

Example of this file:

```bash
# cat .env.gmail (notice that there should not be quotes)
GMAIL_CODE=aa bb cc dd
EMAIL_SENDER=email.address@gmail.com
EMAIL_RECIEVERS=example@email.com another@email.com
```

Take a look at the [.env.example](./.env.example) for an example file.

## Setup the database

```bash
nix develop -c zsh
sqlite3 db/taurudesign.db 'PRAGMA journal_mode=WAL;' && goose up
```

## Log querying

Here are some useful log gueries done with jq

1. Get all logs ordered by date (this could be a good alias)

```bash
jq -s "sort_by(.time)" logs/*
```

2. Get all non 200 status codes

```bash
jq 'map(select(has("status") and .status != 200))'
```
