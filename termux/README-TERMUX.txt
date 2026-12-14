Zcode2Api — Termux package (GLM-5.3 via ZCode Start Plan)
==========================================================

1. In Termux, install Node.js once:   pkg install nodejs
2. Unzip this package and run:        bash start.sh
3. Open the dashboard in your browser: http://127.0.0.1:3101
4. Log in with the AUTH_TOKEN from the .env file (default: aqeel-glm).
   It is localhost-only, but you can change it in .env any time.
5. In the dashboard press "Login Z.AI" and sign in with a SECONDARY
   Z.ai account. Never use your main account for bridges like this.
6. In Neconyan add a connection:
     Base URL: http://127.0.0.1:3101/v1
     API key:  the AUTH_TOKEN from .env
     Model:    GLM-5.3

Notes
- Keep the Termux session running while you chat. Stop with Ctrl+C.
- Accounts and captcha files live in ./data next to the binary.
- First captcha solve downloads small CDN assets into
  ~/.zcode-captcha-cdn-cache — needs internet, one time.
- This is an unofficial bridge. Quota size is whatever the ZCode
  Start Plan gives the account; if requests start failing with
  quota errors, the allowance is used up.
