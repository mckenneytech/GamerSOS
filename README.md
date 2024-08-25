# GamerSOS

## Description

GamerSOS is a revolutionary app designed to connect gamers in times of need. Whether you're stuck on a difficult level, need a teammate for multiplayer games, or just want to chat with fellow gamers, GamerSOS has got you covered. GamerSOS comes in the form of a Discord bot that can be added to any server, allowing users to easily find and connect with other gamers. With GamerSOS, you'll never have to game alone again!

## Usage

GamerSOS supports automatic SOS pings when someone joins the designated SOS voice channel. It also supports manual SOS pings with the `!g` command or just by typing `Gamer SOS` in any channel. The `/gamer-sos` command does the same and can also call for a game tonight or tomorrow. The bot will then send a message to the designated SOS channel alerting anyone with the `Gamer SOS` role that the Gamer SOS flare has been activated, with buttons to join or decline. Your server needs a role named `Gamer SOS` for the ping to work.

## Installation

In order to use GamerSOS, you will need to host it somewhere - either on the cloud or on your own environment. We host it on Heroku, but you can use any hosting service you prefer. The steps below will guide you through local hosting on your own machine so you can get it running, but you'll need to refer to your preferred hosting service's documentation for deployment.

1. Clone the repository: `git clone https://github.com/mckenneytech/GamerSOS.git`
1. Navigate to the project directory: `cd GamerSOS`
1. Copy the `.env.example` file to a new file called `.env`: `cp .env.example .env`
1. Fill in the `.env` file with your Discord bot token, client ID and secret, and invite link with the client ID and permissions
1. Build the Docker image: `docker compose up --build`
1. Open the invite URL you generated and add it to your server

You can view the logs by running `docker compose logs -f`.

## License

[MIT](LICENSE)
