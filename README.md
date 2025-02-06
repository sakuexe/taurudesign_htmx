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

If you want the email sending to work, you need to add a `.env.gmail` file.
In this file there should only be two values on their own rows. `GMAIL_CODE` and
`EMAIL_SENDER`.

Example of this file:

```bash
# cat .env.gmail
aa bb cc dd
email.address@gmail.com
```

> [!NOTE]
> The order matters! You need to put the code before the sender address.
