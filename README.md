# Welcome home

A personalized home assistant with a Bruce Wayne aesthetic: a poised, understated voice that welcomes
you home like the private house manager of a grand estate. Each run creates a fresh, spoken message of
about 30 seconds, ready to play when you walk in the door. When your iPhone joins
the home Wi-Fi, Home Assistant has a new one made and plays it on a Bose SoundTouch speaker.

## What it does

Each message covers, in a few short sentences:

- **A greeting:** always "Welcome home, sir."
- **The weather now:** the conditions, visibility and temperature, and any rain or snow on the way.
- **The outlook:** a one-line summary of the rest of the week, with the average high.
- **The stock market:** the day's best performing US sector and how much it moved. Weekdays only.
- **A suggestion:** something to enjoy that suits the time of day and the weather, such as a walk while
  it's light or a quiet moment watching the rain.

An AI model writes new wording every time, in a warm, understated tone. A voice of your choice reads
it aloud over quiet background music, which starts 2 seconds before the voice, then rises and fades
out at the end.

The Bruce Wayne style is only in the mood. She never mentions him, Batman or anything from that world,
and any draft that does is thrown away and rewritten.

For example:

> Welcome home, sir. It is a quiet Thursday afternoon. Outside, it is cloudy, with very good
> visibility, at eight degrees, though a drizzle is likely later today. The rest of the week is mostly
> snow, with highs averaging six degrees. On the market, energy held the lead, up zero point one
> percent. A solitary walk while the late December light still lasts might clear the mind, sir.

## Setup

All you need to do is fill in the `.env` file. Everything runs in
[Docker](https://www.docker.com/products/docker-desktop/), so there is nothing else to install.

1. Copy the example file:

   ```sh
   cp .env.example .env
   ```

2. Open `.env` and fill in the eleven blank values:

   | Variable | Where to get it |
   | --- | --- |
   | `HOME_LATITUDE`, `HOME_LONGITUDE` | Right-click your city in a maps app |
   | `HOME_TIMEZONE` | Your [time zone's name](https://en.wikipedia.org/wiki/List_of_tz_database_time_zones), such as `Europe/London` |
   | `FINNHUB_API_KEY` | https://finnhub.io/register |
   | `GEMINI_API_KEY` | https://aistudio.google.com/apikey |
   | `GROQ_API_KEY` | https://console.groq.com/keys (Groq, not xAI's Grok) |
   | `FISH_AUDIO_API_KEY` | https://fish.audio/app/api-keys |
   | `FISH_AUDIO_VOICE_REFERENCE_ID` | The last part of the voice's page address: `fish.audio/m/<this part>` |
   | `SPEAKER_HOST` | The SoundTouch's name or IP address, such as `a1b2c3d4e5f6.local` |
   | `HOME_ASSISTANT_IP_ADDRESS` | This computer's address on your network |
   | `HOME_ASSISTANT_WEBHOOK_ID` | Any long random secret: `openssl rand -hex 32` |

   The other values already work as they are. Keep `.env` private, because it holds your keys. Git
   ignores it.

3. With Docker running, try making a message:

   ```sh
   make run
   ```

The message is printed, and the audio is saved to `output/welcome-home.mp3`. Each run replaces the
last one. To play it on a Mac:

```sh
afplay output/welcome-home.mp3
```

## Play it when you get home

1. Run `make start`. Home Assistant and the script now run in the background, and come back whenever
   Docker starts.
2. Open http://localhost:8123 and create your Home Assistant account right away, because until you do,
   anyone on your network can.
3. Run `make link` to print your private link. Keep it secret: it starts a welcome.
4. On the iPhone, open Shortcuts → Automation → New → Wi-Fi. Choose your home network and Run
   Immediately, then add **Get Contents of URL** with your link and the method **POST**.
5. Keep this computer awake and have Docker open at login.
6. In your router, reserve the addresses of this computer and the speaker, so they don't change.

She speaks at most once every 4 hours, because phones drop and rejoin Wi-Fi. To hear her again sooner,
set **Last welcome** in Home Assistant to an earlier time. She speaks about 15
seconds after your phone joins the Wi-Fi, to give you time to get in, at the volume set by
`SPEAKER_VOLUME` in `.env`, and the speaker stays at that volume afterwards.

`make stop` stops everything, and `make logs` shows what it is doing.

The two containers share the `output` folder, which Home Assistant can only read. Home Assistant has
none of your API keys, and nothing else on the network can reach the script.

## How it works

1. **Weather** comes from Open-Meteo, which needs no key.
2. **Stocks** come from Finnhub. The 11 US sectors are compared using the fund that tracks each one.
3. **The message** is written by Gemini. If Gemini fails, Qwen on Groq writes it, then any other model
   Groq offers, then a built-in script that needs no AI.
4. **The voice** is made by Fish Audio.
5. **The music** is mixed in behind the voice, then rises and fades out at the end.

If the weather, the stocks or the music fails, the message goes ahead without it. If Fish Audio
fails, no new audio is made.

## Changing things

| To change | Edit |
| --- | --- |
| The home location, Celsius or Fahrenheit, AI models, voice, speaker volume | `.env`, then `make start` |
| What she says and her tone | `internal/transcript/system_prompt.md` |
| The music | Replace `assets/background-music.wav`, keeping the name |
| The 15-second delay and 4-hour limit | `home-assistant/configuration.yaml`, then `docker compose restart homeassistant` |
| Music volume, intro and fade | The top of `internal/soundtrack/soundtrack.go` |

## Development

| Command | What it does |
| --- | --- |
| `make check` | Runs the linter, type check, unused code check and tests |
| `make format` | Formats the code |

## Troubleshooting

- **"fix these in .env"**: the variables listed are empty or invalid.
- **"leaving out the stock market"**: the Finnhub key is wrong, or the script ran more than about five
  times in a minute, which is over the free limit.
- **"using the built-in message"**: no AI model could write the message. The lines above it say why.
- **Nothing plays when you get home**: check that this computer is awake, then look at `make logs`.
- **"Cannot connect to the Docker daemon"**: open Docker Desktop and try again.
