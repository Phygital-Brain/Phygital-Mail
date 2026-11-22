# ChatGPT uses the Codex login by default, and Grok borrows the client_id of the CLI

Users can use a ChatGPT subscription and a Grok subscription (SuperGrok / X Premium) as model services. They sign in once in the browser. Phygital Mail stores the refresh token in the keychain slot where the API key used to go. The access token stays only in memory, and the address is fixed and cannot be changed.

ChatGPT first used the official OpenAI Sign in with ChatGPT (dynamic client registration, calling `api.openai.com/v1` directly). But real-device testing found that for some accounts (including Plus), `POST /v1/responses` returns 403 `subscription_sharing_user_not_eligible`. So **now the default is the Codex CLI login** (borrowing its client_id, address `chatgpt.com/backend-api/codex`). The official flow stays in the code and tests, and the two are told apart by the `base_url` of the service. Grok borrows the public client_id of the Grok CLI and signs in with a device code (no port is used).

## Consequences

- Borrowing the client_id of the Codex CLI and of the Grok CLI has no official third-party program. OpenAI and xAI can restrict it at any time. This is a terms-of-service risk that we accept on purpose. Once the official eligibility problem is solved, the ChatGPT tile will offer two entries.
- If writing the keychain fails after a refresh rotation, the server has already accepted the new refresh token but it was not saved locally. The next call gets `invalid_grant` and asks to sign in again. This is the same as the current state of mail accounts.
- The ChatGPT access token is renewed every hour. When the engine finds that cfg differs only in `APIKey`, it replaces the instance directly and does not cancel running requests.
