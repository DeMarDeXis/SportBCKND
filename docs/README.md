# _SportThunder_ REST server

![Wallpaper](wallpaper.png)

## Stack:
- Language: Go
- Router: go-chi + go-chi/chi/v5/middleware
- Database: PostgreSQL
- JWT: JWT-go
- Migrate: migrate-go
- Docs: swagger
- Integration with AdminApp: Go/spf13/Cobra + Excelize

### Some routes and their descriptions

- **POST** > sign_up = '***/auth/sign-up***'
    - JSON-Body:
  ```
  {
  "name": "Tim",
  "username": "TimAnderson7",
  "password": "qwerty"
  }
  ```


- **POST** > sign_in = '***/auth/sign-in***'
  - JSON-Body:
  ```
  {
  "username": "TimAnderson7",
  "password": "qwerty"
  }
  ```
  - Output:
  ```
  {
  "token": "<HERE_IS_TOKEN>"
  }
  ```

- **POST** > AddFavouriteTeam = '***/app/add_favourite_team/{id}***'
  - Output:
  ```
  {"id":4}
  ```
  
- **DELETE** > DeleteFavouriteTea = '***/del_favourite_team/{id}***'

## Group NHL routes

- **GET** > GetTeams = '***/app/nhl/teams***'
  - Bearer-Token:
  ```
  "JWt-token": "<token>"
  ```
  - Output:
  ```
  [
    {
    "id": 1,
    "img_url": "https://content.sportslogos.net/logos/1/1736/full/anaheim_ducks_logo_primary_20253347.png",
    "abbr": "ANA",
    "name": "Anaheim Ducks",
    "conference": "Western",
    "division": "Pacific"
    },
    {
    "id": 2,
    "img_url": "https://content.sportslogos.net/logos/1/3/full/boston_bruins_logo_primary_2025_sportslogosnet-7260.png",
    "abbr": "BOS",
    "name": "Boston Bruins",
    "conference": "Eastern",
    "division": "Atlantic"
    },
    {
    "id": 3,
    "img_url": "https://content.sportslogos.net/logos/1/4/full/buffalo_sabres_logo_primary_20212495.png",
    "abbr": "BUF",
    "name": "Buffalo Sabres",
    "conference": "Eastern",
    "division": "Atlantic"
    },
    {
    "id": 4,
    "img_url": "https://www.sportslogos.net/logos/view/fotih31tn5r345nufo5xxayh3/Carolina-Hurricanes-Logo/2000/Primary-Logo",
    "abbr": "CAR",
    "name": "Carolina Hurricanes",
    "conference": "Eastern",
    "division": "Metropolitan"
    .............................
    }
  ]
  ```

- **GET** > GetTheTeam = '***/team/{id}***'
  - Bearer-Token:
  ```
  "JWT-token": "<token>"
  ```
  - Output:
  ```
  {
  "id": 6,
  "img_url": "https://content.sportslogos.net/logos/1/5/full/calgary_flames_logo_primary_20212695.png",
  "abbr": "CGY",
  "name": "Calgary Flames",
  "conference": "Western",
  "division": "Pacific"
  }
  ```

- **GET** > GetTheTeam'sRoster = '***/team/{id}/roster***'
  - Bearer-Token:
  ```
  "JWT-token": "<token>"
  ```
  - Output:
  ```
  {
  "id_team": 6,
  "name": "Calgary Flames",
  "roster": [
  {
  "id": 530,
  "number": "4",
  "name": "Rasmus",
  "surname": "Andersson",
  "position": "D",
  "s/f": "R",
  "age": "28",
  "acquired": "2015",
  "birthplace": "Malmo, Sweden",
  "role": "(A)",
  "injured": false
  },
  {
  "id": 531,
  "number": "11",
  "name": "Mikael",
  "surname": "Backlund",
  "position": "C",
  "s/f": "L",
  "age": "35",
  "acquired": "2007",
  "birthplace": "Vasteras, Sweden",
  "role": "(C)",
  "injured": false
  },
  ............................
  ```

- **GET** > GetTheTeam'sSchedule = '***/team/{id}/schedule/***'
  - Bearer-Token:
  ```
  "JWT-token": "<token>"
  ```
  - Output:
  ```
  [
  {
  "date_game": "2024-10-09T00:00:00Z",
  "time_game": "0000-01-01T22:00:00Z",
  "visitor_team": "",
  "home_team": "",
  "visitor_score": 6,
  "home_score": 5,
  "attendance": 18850,
  "game_duration": "2:44",
  "is_overtime": true,
  "venue": null,
  "notes": "",
  "created_at": "0001-01-01T00:00:00Z",
  "updated_at": "0001-01-01T00:00:00Z"
  },
  {
  "date_game": "2024-10-12T00:00:00Z",
  "time_game": "0000-01-01T22:00:00Z",
  "visitor_team": "",
  "home_team": "",
  "visitor_score": 3,
  "home_score": 6,
  "attendance": 19289,
  "game_duration": "2:38",
  "is_overtime": false,
  "venue": null,
  "notes": "",
  "created_at": "0001-01-01T00:00:00Z",
  "updated_at": "0001-01-01T00:00:00Z"
  },
  {
  "date_game": "2024-10-13T00:00:00Z",
  "time_game": "0000-01-01T20:00:00Z",
  "visitor_team": "",
  "home_team": "",
  "visitor_score": 4,
  "home_score": 1,
  "attendance": 18347,
  "game_duration": "2:29",
  "is_overtime": false,
  "venue": null,
  "notes": "",
  "created_at": "0001-01-01T00:00:00Z",
  "updated_at": "0001-01-01T00:00:00Z"
  },
  {
  "date_game": "2024-10-15T00:00:00Z",
  "time_game": "0000-01-01T21:00:00Z",
  "visitor_team": "",
  "home_team": "",
  "visitor_score": 1,
  "home_score": 3,
  "attendance": 16242,
  "game_duration": "2:27",
  "is_overtime": false,
  "venue": null,
  "notes": "",
  "created_at": "0001-01-01T00:00:00Z",
  "updated_at": "0001-01-01T00:00:00Z"
  },
  ............................
  ```

- **GET** > GetLastGamesResult = '***/schedule/last/{id}***'
  - Bearer-Token:
  ```
  "JWT-token": "<token>"
  ```
  - Output:
  ```
  [
  {
  "date_game": "2025-06-15T00:00:00Z",
  "time_game": "0000-01-01T19:30:00Z",
  "visitor_team": "Toronto Maple Leafs",
  "home_team": "Boston Bruins",
  "visitor_score": 4,
  "home_score": 5,
  "attendance": 19000,
  "game_duration": "02:30",
  "is_overtime": false,
  "venue": "TampaBay",
  "notes": "Success",
  "created_at": "0001-01-01T00:00:00Z",
  "updated_at": "0001-01-01T00:00:00Z"
  },
  {
  "date_game": "2025-04-05T00:00:00Z",
  "time_game": "0000-01-01T22:00:00Z",
  "visitor_team": "Vegas Golden Knights",
  "home_team": "Calgary Flames",
  "visitor_score": 3,
  "home_score": 2,
  "attendance": 18104,
  "game_duration": "2:46",
  "is_overtime": true,
  "venue": null,
  "notes": "",
  "created_at": "0001-01-01T00:00:00Z",
  "updated_at": "0001-01-01T00:00:00Z"
  },
  ............................
  ```