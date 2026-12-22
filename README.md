# JongMe (จองมี)

A Facebook Messenger chatbot that takes bookings for small businesses. A shop
owner connects their Facebook page and sets opening hours and services.
Customers then book through the page's Messenger chat, and bookings land on the
owner's dashboard.

I built it in 2020 as my senior project for the Computer Engineering degree at
Kasetsart University. The Go backend, the Messenger bot and the Vue web app are
all mine. In 2026 I updated it so anyone can run it without a Facebook app (see
[What changed in 2026](#what-changed-in-2026)).

<p align="center">
  <img src="docs/demo.gif" alt="Owner logs in and sets hours; a customer books a haircut through the Messenger bot and confirms; the booking appears on the dashboard" width="360">
</p>

The GIF runs in demo mode. Messenger is replaced by a chat simulator that sends
the same webhook events Facebook would, so everything behind the webhook is the
real bot.

## Run it

```sh
docker compose up --build
```

Open <http://localhost:8080>, then:

- **Shop owner:** click **เข้าใช้งานผ่าน FACEBOOK** ("Log in with Facebook"). In
  demo mode this logs you in as a demo owner with the page *JongMe Demo Salon*.
- **Customer:** open <http://localhost:8080/demo/chat> and tap **จองบริการ ·
  Book** to start a booking in the chat simulator.

No credentials needed. To connect a real Facebook app and page, copy
`.env.example` to `.env`, set `DEMO_MODE=false` and fill in the app ID, secret
and webhook verify token.

## How it works

```mermaid
flowchart LR
    C([Customer]) -- chats --> M[Facebook Messenger]
    M -- webhook events --> W["/api/fb/webhook"]
    subgraph Backend [Go backend · fasthttp]
        W --> S[Step handler]
        S -- Send API --> G[Graph API client]
        R[REST API]
    end
    G -- replies, quick replies, buttons --> M
    S <--> DB[(MongoDB)]
    R <--> DB
    M -. web_url button .-> V[Booking webview · Vue]
    V --> R
    O([Shop owner]) -- Facebook Login --> D[Dashboard · Vue]
    D --> R
```

**Onboarding.** The owner logs in with Facebook OAuth. The backend exchanges the
code for a long-lived user token and lists the pages they manage. When they pick
one, it stores the page token, subscribes the app to the page's webhook, and
installs a *Get Started* button and a persistent menu (จองบริการ "Book",
ยกเลิกการจอง "Cancel booking").

**Booking conversation.** The bot keeps no session state. Each menu item, quick
reply and button carries a JSON payload with a `step_id` and the IDs it needs,
and the webhook handler dispatches on `step_id`:

| step_id | Trigger | Bot reply |
|---|---|---|
| 1 | Menu: Book | Quick replies listing the page's services |
| 2 | Picks a service | Button opening the booking webview (date, time slot, name, phone) |
| — | Submits the webview | "การจองสำเร็จ" (booking made) with the date and time, and Yes/No quick replies |
| 3 / 4 | Yes / No | Confirms the booking (status → approved) or deletes it |
| −1 | Menu: Cancel booking | Quick replies listing the customer's pending bookings |
| −2 | Picks one | Deletes it and confirms |

Because the payload carries all the state, the conversation survives restarts
and can be handled by any instance.

**Owner side.** The dashboard lists bookings by month, split into approved and
waiting. Settings cover opening hours, a lunch break, open days, and per-service
duration and capacity. These drive the time slots offered in the webview.

## Demo mode

Every call to Facebook goes through one interface, `network.Client`. With
`DEMO_MODE=true`, [`backend/app/demo`](backend/app/demo) swaps in a fake client:

- OAuth, `/me` and `/me/accounts` return a demo owner and page.
- Messages the bot sends through the Send API go to an in-memory outbox instead
  of Messenger. `GET /api/demo/messages` serves it.
- On start, the backend seeds the demo page, three services and two bookings.

The chat simulator ([`ChatSimulator.vue`](frontend/src/pages/Demo/ChatSimulator.vue))
posts real webhook events to `/api/fb/webhook`, polls the outbox, and renders
text, quick replies and web-URL buttons the way Messenger does, including the
booking webview. None of the bot or booking code knows it is in demo mode.

## Stack

- **Backend:** Go, fasthttp, MongoDB, JWT, Facebook Graph & Messenger Send API
- **Frontend:** Vue 2, Vuex, Vue Router, Ant Design Vue
- **Run:** Docker Compose (MongoDB, Go API, nginx serving the Vue build and
  proxying `/api`)

## What changed in 2026

The first commit is the 2020 code with secrets removed and config moved to environment variables. On top of it:

- **Runs today.** Go modules (the original built in GOPATH mode on Go 1.13),
  multi-stage Dockerfiles, and one `docker compose up`. The frontend builds on
  Node 12.16 because its early-2020 lockfile pins a Babel release that newer
  Node rejects.
- **No secrets in code.** The Facebook app secret, JWT secret, Firebase config
  and production URL now come from environment variables. Image uploads fall
  back to the backend when Firebase isn't configured.
- **Demo mode and chat simulator**, described above.
- **Bugs found while getting it running:**
  - The booking webview sent the Messenger confirmation only for slots on the
    middle of the three days it shows. Bookings on the other two days got no
    reply.
  - The dashboard opened on the *Approved* tab but loaded *waiting* bookings.
  - A malformed struct tag (`json:image_url"`) dropped the image URL when a
    service was updated.
  - Booking and service creation, and the dashboard's filter query, called
    URLs without the trailing slash the router expects. That caused redirects
    that broke behind a proxy.
  - The upload endpoint saved files under the client-supplied name and
    returned nothing. It now strips paths and returns the stored file's URL.
  - Every login printed the user's JWT to the server log.

`scripts/record_demo.py` drives the demo in a headless browser and regenerates
`docs/demo.gif`.

## License

MIT
