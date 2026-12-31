# Welcome home

A personalized home assistant with a Bruce Wayne aesthetic: a poised, understated voice that welcomes
you home like the private house manager of a grand estate. Each run creates a fresh, spoken message of
about 30 seconds, ready to play when you walk in the door. It is the first part of a Home Assistant
setup that will play it on a Bose SoundTouch speaker.

## What it does

Each message covers, in a few short sentences:

- **A greeting:** always "Welcome home, sir."
- **The weather now:** the conditions, visibility and temperature, and any rain or snow on the way.
- **The outlook:** a one-line summary of the rest of the week, with the average high.
- **The stock market:** the day's best performing US sector and how much it moved.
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

It only creates the audio file for now. It doesn't play it on a speaker or control anything in the
home yet.

## Setup

All you need to do is fill in the `.env` file. Everything runs in
[Docker](https://www.docker.com/products/docker-desktop/), so there is nothing else to install.

1. Copy the example file:

   ```sh
   cp .env.example .env
   ```

2. Open `.env` and fill in the five blank values:

   | Variable | Where to get it |
   | --- | --- |
   | `FINNHUB_API_KEY` | https://finnhub.io/register |
   | `GEMINI_API_KEY` | https://aistudio.google.com/apikey |
   | `GROQ_API_KEY` | https://console.groq.com/keys (Groq, not xAI's Grok) |
   | `FISH_AUDIO_API_KEY` | https://fish.audio/app/api-keys |
   | `FISH_AUDIO_VOICE_REFERENCE_ID` | The last part of the voice's page address: `fish.audio/m/<this part>` |

   The other values already work as they are. Keep `.env` private, because it holds your keys. Git
   ignores it.

3. With Docker running, create the message:

   ```sh
   make run
   ```

The message is printed, and the audio is saved to `output/welcome-home.mp3`. Each run replaces the
last one. To play it on a Mac:

```sh
afplay output/welcome-home.mp3
```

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
| Celsius or Fahrenheit, AI models, voice | `.env` |
| What she says and her tone | `internal/transcript/system_prompt.md` |
| The home location | The top of `cmd/welcome-home/main.go` |
| The music | Replace `assets/background-music.wav`, keeping the name |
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
- **"Cannot connect to the Docker daemon"**: open Docker Desktop and try again.
