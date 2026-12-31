# API

A small API for other programs, such as Home Assistant, Apple Shortcuts or your own scripts. It reads your habits and logs for you. Only what is described here is meant for other programs; everything else below `/api/` belongs to the app itself and can change at any time.

- [Tokens](#tokens)
- [Endpoints](#endpoints)
- [Errors](#errors)
- [Home Assistant](#home-assistant)
- [Apple Shortcuts](#apple-shortcuts)

## Tokens

Create a token in the app under **Settings → Login and security → API tokens**. It is shown once, so copy it right away. You can have up to 20.

| Permission | |
| --- | --- |
| Read | Read your habits |
| Read and log | Read your habits and log for them |

Send the token in the `Authorization` header of every request:

```sh
curl https://habits.example.com/api/v1/habits \
  -H "Authorization: Bearer ht_YOUR_TOKEN"
```

A token does not work in the address or as a cookie. Use HTTPS, because anyone who can read the request can read the token.

A token is valid until you revoke it. Changing your password or logging out other devices keeps it. A password reset link removes all tokens, and deleting your account does too.

Web pages on other domains cannot use the API, because the server sends no CORS headers.

## Endpoints

All bodies and answers are JSON. The API covers the habits you take part in, without archived ones.

**Days** are written as `2026-12-30`. Without a day, “today” is the date in the time zone in which you last used the app, or in UTC if that is not known. A day lasts until 4:00, unless you end it in the app after midnight.

### A habit

```json
{
  "id": "3f1c8a2e-7b94-4d1a-9e6f-2c8a1b0d4e57",
  "name": "Drink water",
  "emoji": "💧",
  "unit": "ml",
  "target": 2000,
  "step": 250,
  "schedule": "daily",
  "count_today": 750,
  "done_today": false,
  "due_today": true,
  "paused": false,
  "streak": 12,
  "streak_unit": "days",
  "week_done": 2
}
```

| Field | |
| --- | --- |
| `id` | Id of the habit. It is also in the address of its page in the app. |
| `unit` | Unit of the counts, empty without one |
| `target` | Count that completes a day. In a group habit your own target, if you have set one; the same goes for `step`. |
| `step` | What is added when no `amount` is given |
| `schedule` | `daily`, `weekdays`, `weekly` (a number of times per week) or `quit` (a habit to quit) |
| `count_today` | What is logged for today. For a habit to quit, more than 0 means a relapse. |
| `done_today` | Whether today's target is reached. Always `false` for a habit to quit. |
| `due_today` | Whether the habit is expected today. It stays `true` once the habit is done. Always `false` for a habit to quit. |
| `paused` | Whether you are on a break from it today |
| `streak` | Current streak |
| `streak_unit` | `weeks` for the schedule `weekly`, otherwise `days` |
| `week_done` | Completed days this week, from Monday. Always 0 for a habit to quit. |

New fields can be added later, so ignore those you do not know.

### `GET /api/v1/habits`

Lists your habits in the order of the app.

```sh
curl https://habits.example.com/api/v1/habits \
  -H "Authorization: Bearer ht_YOUR_TOKEN"
```

The answer is an array of [habits](#a-habit), `[]` without any.

### `GET /api/v1/habits/{id}`

Returns one [habit](#a-habit).

```sh
curl https://habits.example.com/api/v1/habits/3f1c8a2e-7b94-4d1a-9e6f-2c8a1b0d4e57 \
  -H "Authorization: Bearer ht_YOUR_TOKEN"
```

### `POST /api/v1/habits/{id}/log`

Adds to what is logged for a day and returns the [habit](#a-habit). Several requests at once all count.

```sh
curl -X POST https://habits.example.com/api/v1/habits/3f1c8a2e-7b94-4d1a-9e6f-2c8a1b0d4e57/log \
  -H "Authorization: Bearer ht_YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"amount": 250, "day": "2026-12-30"}'
```

| Field | |
| --- | --- |
| `amount` | Whole number to add, by default one step of the habit. A negative one takes away, but the count never goes below 0. |
| `day` | By default today |

Both are optional, and so is the whole body. For a habit to quit, a request without a body logs a relapse today.

Repeating a request adds again. If a program retries after errors, set the day instead:

### `PUT /api/v1/habits/{id}/days/{day}`

Sets what is logged for a day, whatever was there before, and returns the [habit](#a-habit). 0 removes the entry.

```sh
curl -X PUT https://habits.example.com/api/v1/habits/3f1c8a2e-7b94-4d1a-9e6f-2c8a1b0d4e57/days/2026-12-30 \
  -H "Authorization: Bearer ht_YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"count": 3}'
```

## Errors

An error has a status and a code:

```json
{ "error": "invalid_token" }
```

| Status | Code | |
| --- | --- | --- |
| 400 | `invalid_input` | The body is not valid, has an unknown field, the day does not exist or lies in the future, or a count is not a whole number from 0 to 100,000 |
| 400 | `before_joining` | You joined the group habit after that day |
| 401 | `invalid_token` | The token is missing, wrong or revoked |
| 403 | `read_only_token` | The token can only read |
| 403 | `forbidden` | The habit is archived, or you have not joined this group habit |
| 404 | `not_found` | There is no such habit for you, or no such address |
| 409 | `entry_in_use` | The entry has a photo, reactions or comments, which removing it would delete. Do that in the app. |
| 500 | `server_error` | Something went wrong on the server; its log says what |

## Home Assistant

Put the token into `secrets.yaml`, including the word `Bearer`, because a secret replaces the whole value:

```yaml
habit_tracker_auth: "Bearer ht_YOUR_TOKEN"
```

### Show a habit

This [RESTful sensor](https://www.home-assistant.io/integrations/sensor.rest/) in `configuration.yaml` shows today's count and has the rest as attributes. The permission “Read” is enough.

```yaml
sensor:
  - platform: rest
    name: "Water today"
    unique_id: habit_tracker_water
    resource: https://habits.example.com/api/v1/habits/3f1c8a2e-7b94-4d1a-9e6f-2c8a1b0d4e57
    headers:
      Authorization: !secret habit_tracker_auth
    value_template: "{{ value_json.count_today }}"
    unit_of_measurement: "ml"
    json_attributes:
      - target
      - done_today
      - streak
    scan_interval: 300
```

For several values of one habit, the [RESTful integration](https://www.home-assistant.io/integrations/rest/) needs only one request for all of them:

```yaml
rest:
  - resource: https://habits.example.com/api/v1/habits/3f1c8a2e-7b94-4d1a-9e6f-2c8a1b0d4e57
    headers:
      Authorization: !secret habit_tracker_auth
    scan_interval: 300
    sensor:
      - name: "Water today"
        value_template: "{{ value_json.count_today }}"
        unit_of_measurement: "ml"
      - name: "Water streak"
        value_template: "{{ value_json.streak }}"
    binary_sensor:
      - name: "Water done"
        value_template: "{{ value_json.done_today }}"
```

### Log from an automation

A [RESTful command](https://www.home-assistant.io/integrations/rest_command/) in `configuration.yaml` becomes an action. The token needs the permission “Read and log”.

```yaml
rest_command:
  log_habit:
    url: "https://habits.example.com/api/v1/habits/{{ habit }}/log"
    method: post
    headers:
      Authorization: !secret habit_tracker_auth
    content_type: "application/json"
    payload: '{"amount": {{ amount | int }}}'
```

For example, to log a glass of water with a button helper:

```yaml
automation:
  - alias: "Log a glass of water"
    triggers:
      - trigger: state
        entity_id: input_button.water
    actions:
      - action: rest_command.log_habit
        data:
          habit: 3f1c8a2e-7b94-4d1a-9e6f-2c8a1b0d4e57
          amount: 250
```

The filter `int` is there because Home Assistant stores numbers such as `250.0`, which are refused.

The sensor follows at its next update. Restart Home Assistant after changing `configuration.yaml`.

## Apple Shortcuts

To log with a tap, by voice or from an automation:

1. Create a token with the permission “Read and log”.
2. In the Shortcuts app, create a shortcut and add the action **Get Contents of URL**.
3. Enter the address `https://habits.example.com/api/v1/habits/3f1c8a2e-7b94-4d1a-9e6f-2c8a1b0d4e57/log`, with the id of your habit.
4. Open the options of the action and choose the method **POST**.
5. Add a header with the key `Authorization` and the text `Bearer ht_YOUR_TOKEN`.
6. To log something other than one step, choose **JSON** as the request body and add a number field `amount`, such as 250.

To see the result, add **Get Dictionary Value** for the key `count_today` and then **Show Result**.

Whoever gets a copy of the shortcut gets the token with it, so remove the header before you share it.
