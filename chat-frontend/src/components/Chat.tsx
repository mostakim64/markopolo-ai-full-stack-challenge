import React, {useEffect, useRef, useState} from "react";

type Message = {
    type: "user" | "bot";
    text: string;
};

const WS_URL = "ws://localhost:8086/ws";

export const Chat: React.FC = () => {
    const [messages, setMessages] = useState<Message[]>([]);
    const [input, setInput] = useState("");
    const ws = useRef<WebSocket | null>(null);
    const messagesEndRef = useRef<HTMLDivElement>(null);

    useEffect(() => {
        ws.current = new WebSocket(WS_URL);
        ws.current.onmessage = (event) => {
            try {
                const data = JSON.parse(event.data);
                const msgText =
                    typeof data === "string" ? data : JSON.stringify(data, null, 2);
                setMessages((prev) => [...prev, {type: "bot", text: msgText}]);
            } catch (err) {
                console.error(err);
            }
        };
        return () => ws.current?.close();
    }, []);

    useEffect(() => {
        messagesEndRef.current?.scrollIntoView({behavior: "smooth"});
    }, [messages]);

    const sendMessage = () => {
        if (!input.trim()) return;

        setMessages((prev) => [...prev, {type: "user", text: input}]);

        let payload: any = {};
        const lower = input.toLowerCase();
        if (lower.includes("hi")) {
            payload = {action: "hi", msg:""};
        }else if (lower.includes("connect shopify")) {
            payload = {action: "connect", source: "Shopify"};
        } else if (lower.includes("connect gtm")) {
            payload = {action: "connect", source: "GTM"};
        } else if (lower.includes("connect facebook")) {
            payload = {action: "connect", source: "Facebook Page"};
        } else if (lower.includes("set channels")) {
            payload = {
                action: "set_channels",
                channels: ["Email", "SMS", "Push", "WhatsApp"],
            };
        } else if (lower.includes("create campaign")) {
            payload = {action: "create_campaign", intent: "new_arrivals"};
        } else if (lower.includes("help")) {
            payload = {action: "help", topic: "all"}
        } else {
            payload = {action: "ask", query: lower};
        }

        ws.current?.send(JSON.stringify(payload));
        setInput("");
    };

    return (
        <div className="flex flex-col h-screen bg-gray-100 p-4">
            <div className="flex-1 overflow-y-auto mb-4">
                {messages.map((msg, idx) => (
                    <div
                        key={idx}
                        className={`my-2 p-2 rounded-lg max-w-xl whitespace-pre-wrap ${
                            msg.type === "user"
                                ? "bg-blue-500 text-white self-end ml-auto"
                                : "bg-gray-200 text-black self-start"
                        }`}
                    >
                        {msg.text}
                    </div>
                ))}
                <div ref={messagesEndRef}/>
            </div>

            <div className="flex">
                <input
                    className="flex-1 p-2 rounded-l-lg border border-gray-300"
                    value={input}
                    onChange={(e) => setInput(e.target.value)}
                    onKeyDown={(e) => e.key === "Enter" && sendMessage()}
                    placeholder="Type your command..."
                />
                <button
                    className="bg-blue-500 text-white p-2 rounded-r-lg"
                    onClick={sendMessage}
                >
                    Send
                </button>
            </div>
        </div>
    );
};
