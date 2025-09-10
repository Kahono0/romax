# romax

A slot game game server.

## how to play

To begin, the client sends a request to start and gets the initial game state, i.e balance and game id.

```http
GET /start
```

Response:

```json
{
  "game_id": "game_757454",
  "balance": 2000,
  "win_amount": 0
}
```

To play, the client sends a request with the previous game state and bet amount.
_We are sending the whole game state to keep the server stateless. We assume the player will not be able to alter the previous state._

```http
POST /play
Content-Type: application/json

{
  "previous_state": {
    "game_id": "game_757454",
    "balance": 2000,
    "win_amount": 0
  },
  "bet": 6.0
}
```

Response:

```json
{
  "game": {
    "game_id": "game_757454",
    "state": [
      [3, 3, 0, 0, 2],
      [4, 1, 3, 6, 5],
      [0, 6, 4, 6, 4]
    ],
    "bet": 6,
    "win_amount": 4.0200000000000005,
    "balance": 1998.02
  }
}
```

## notes
Winning or loosing is a 50/50 chance.
The amount to be won is determined by the payline and symbols in that payline. If a player is to win, the payline and symbols are randomly chosen.
The amount to be won is then calculated based on the symbol's payout multiplier, the number of symbols in the payline, and the bet amount.
