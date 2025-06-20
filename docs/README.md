# All routes and their descriptions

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
  
# **_IN PROGRESS_**