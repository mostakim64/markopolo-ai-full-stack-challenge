# Chat Platform with LLM Integration
### Environment Variables
- `OPENAI_API_KEY` → Your OpenAI API key


### WebSocket API
- Connect to `ws://localhost:8080/ws`
- Send a message (e.g. `{ "query": "Show me recent sales from Shopify" }`)
- Receive LLM-enhanced responses + campaign JSON suggestions


### Example Campaign JSON
```json
{
"audience": "High-value Shopify customers",
"channel": "Email",
"message": "Exclusive discount just for you!",
"timing": "Optimal time based on GTM data"
}
```


---


## 💻 Frontend (React + Tailwind)


### Features
- Real-time chat UI
- Connects to backend WebSocket
- Streams LLM responses (token-by-token)
- Displays campaign JSON payloads


### Setup
```bash
cd chat-frontend


# Install dependencies
npm install


# Run dev server
npm start
```


### TailwindCSS Fix
If you see errors like `tailwind: command not found`:
```bash
npm install -D tailwindcss postcss autoprefixer
npx tailwindcss init -p
```


Ensure your `postcss.config.js` looks like:
```js
module.exports = {
plugins: {
tailwindcss: {},
autoprefixer: {},
},
};
```


---


## ⚡ Example Flow
1. User asks: *“What’s trending on Facebook page?”*
2. Backend fetches from **Facebook connector**, adds context
3. LLM generates answer + campaign payload
4. Frontend displays:
- Human-readable LLM response
- Campaign JSON suggestion


---


## 🛠️ Roadmap
- [ ] Add CRM + Review Sites connectors
- [ ] Multi-channel campaign execution
- [ ] Authentication & user profiles
- [ ] Deployment guide (Docker + cloud hosting)


---


## 📜 License
MIT