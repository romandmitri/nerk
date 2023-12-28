import { App } from "@/src/entry/App";
import { createRoot } from "react-dom/client";

const root = document.createElement("div");
root.className = "Root";
document.body.appendChild(root);

createRoot(root).render(<App />);
