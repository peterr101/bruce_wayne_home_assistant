# Architecture

How the iPhone, Home Assistant, the `welcome-home` program and the speaker connect.

## Connections

Containers need Linux, so Docker Desktop runs them in a small Linux virtual machine (VM) on the Mac.
A request has to cross from the Mac into the VM, then into the container. The
numbers match the steps in the next section.

```text
                         iPhone
                            │ 1. POST /api/webhook/<secret>
                            ▼
┌─ Your Mac ────────────────────────────────────────────────────────────────────────┐
│                                                                                   │
│  ┌─────────────────────────────────────────────────────────────────────────────┐  │
│  │ Docker Desktop, listening on port 8123                                      │  │
│  └─────────────────────────────────────────────────────────────────────────────┘  │
│    ▲                      │ on to homeassistant                                   │
│    │                      │                                                       │
│    │   ┌─ Linux VM ───────┼────────────────────────────────────────────────────┐  │
│    │   │                  │                                                    │  │
│    │   │  ┌───────────────┼────────────────── Private network (a bridge) ───┐  │  │
│    │   │  │               │                                                 │  │  │
│    │   │  │               ▼                                                 │  │  │
│    │   │  │  ┌─ homeassistant ─────────┐               ┌─ welcome-home ──┐  │  │  │
│    │   │  │  │                         │ 3. POST :8080 │                 │  │  │  │
│    │   │  │  │ 2. Under 4 hours? Stop  │──────────────▶│                 │  │  │  │
│    │   │  │  │                         │               │ 4. Makes the MP3│  │  │  │
│    │   │  │  │ 7. Waits out the 15 s   │◀──────────────│                 │  │  │  │
│    │   │  │  │                         │ 6. 204 = ready│                 │  │  │  │
│    │   │  │  │                         │               │                 │  │  │  │
│    │   │  │  └─────────────────────────┘               └─────────────────┘  │  │  │
│    │   │  │      │                ▲                             │           │  │  │
│    │   │  │      │                │ 11. Reads      5. Saves the │           │  │  │
│    │   │  │      │                │     the MP3       MP3       │           │  │  │
│    │   │  │      │                │                             │           │  │  │
│    │   │  └──────┼────────────────┼─────────────────────────────┼───────────┘  │  │
│    │   │         │                │                             │              │  │
│    │   └─────────┼────────────────┼─────────────────────────────┼──────────────┘  │
│    │             │                │                             ▼                 │
│    │             │          ┌───────────────────────────────────────────────┐     │
│    │             │          │ ./output/welcome-home.mp3 (one real folder)   │     │
│    │             │          └───────────────────────────────────────────────┘     │
│    │             │                                                                │
└────┼─────────────┼────────────────────────────────────────────────────────────────┘
     │             │
     │ 10. Asks    │ 8. Set volume (port 8090)
     │ 12. Gets it │ 9. Play link (port 8091)
     ▼             ▼
  ┌─ Speaker ───────────────────────────────┐
  │ 13. Plays the MP3                       │
  └─────────────────────────────────────────┘
```

- **Only Home Assistant can be reached from the network**, because `compose.yaml` opens port 8123 for
  it. `welcome-home` has no open port, so only Home Assistant can call it.
- **The containers find each other by name.** `http://welcome-home:8080` goes straight across the
  private network and never leaves the VM.
- **Both containers use the same real folder.** Nothing is copied: `welcome-home` saves the MP3 there,
  and Home Assistant can only read it.
- **The speaker downloads the MP3 itself.** Home Assistant only sends it a link (9), so the speaker
  comes back in through port 8123 to get the file (10 to 12).
- **Not drawn:** in step 4, `welcome-home` also calls the weather, stock, AI and voice services on the
  internet.

## What happens when you get home

Each arrow points from the sender to the receiver.

```text
  iPhone           homeassistant           welcome-home               Speaker
     │                   │                       │                       │
     │ 1. POST webhook   │                       │                       │
     │──────────────────▶│                       │                       │
     │                   │                       │                       │
     │                   │ 2. Under 4 hours since│                       │
     │                   │    the last one? Stop.│                       │
     │                   │                       │                       │
     │                   │ 3. POST /welcome      │                       │
     │                   │──────────────────────▶│                       │
     │                   │                       │                       │
     │                   │                       │ 4. Writes the message,│
     │                   │                       │    makes the voice,   │
     │                   │                       │    adds music         │
     │                   │                       │                       │
     │                   │                       │ 5. Saves the MP3      │
     │                   │                       │                       │
     │                   │ 6. 204 = ready        │                       │
     │                   │◀──────────────────────│                       │
     │                   │                       │                       │
     │                   │ 7. Waits for the rest │                       │
     │                   │    of the 15 seconds  │                       │
     │                   │                       │                       │
     │                   │ 8. Set the volume (port 8090)                 │
     │                   │──────────────────────────────────────────────▶│
     │                   │                       │                       │
     │                   │ 9. Play this link (port 8091)                 │
     │                   │──────────────────────────────────────────────▶│
     │                   │                       │                       │
     │                   │ 10. GET /local/welcome/welcome-home.mp3 :8123 │
     │                   │◀──────────────────────────────────────────────│
     │                   │                       │                       │
     │                   │ 11. Reads the MP3     │                       │
     │                   │     from ./output     │                       │
     │                   │                       │                       │
     │                   │ 12. Sends the MP3     │                       │
     │                   │──────────────────────────────────────────────▶│
     │                   │                       │                       │
     │                   │                       │     13. Plays the MP3 │
```

| Step | What happens | Where it's set up |
| --- | --- | --- |
| 1 | The iPhone joins the Wi-Fi and calls `http://<your Mac's IP>:8123/api/webhook/<secret>` | The iPhone Shortcut (`make link` prints the address) |
| 2 | Home Assistant stops here if the last welcome was under 4 hours ago | `conditions` in `home-assistant/configuration.yaml` |
| 3 | Home Assistant asks for a new message at `http://welcome-home:8080/welcome` | `create_welcome_message` in the same file |
| 4 | The program gets the weather and stocks, then makes the MP3 | `createMessage` in `cmd/welcome-home/main.go` |
| 5 | It saves the MP3 in the shared `output` folder | `save` in `cmd/welcome-home/main.go` |
| 6 | It answers 204, meaning the MP3 is ready. Any other answer stops the automation | `internal/server/server.go` |
| 7 | Home Assistant waits until 15 seconds after step 1, or not at all if that has passed | `play_after_seconds` in `configuration.yaml` |
| 8 | Home Assistant sets the speaker's volume, and carries on if that fails | `set_speaker_volume` in `configuration.yaml` |
| 9 | Home Assistant sends the speaker a link to the MP3, not the audio itself | `play_on_speaker` in `configuration.yaml` |
| 10 | The speaker asks for the MP3 through port 8123 | `AUDIO_URL` in `compose.yaml` |
| 11 | Home Assistant reads the MP3 from the shared folder | `volumes` in `compose.yaml` |
| 12 | Home Assistant sends the MP3 to the speaker | Built into Home Assistant |
| 13 | The speaker plays the MP3 | Built into the speaker |
