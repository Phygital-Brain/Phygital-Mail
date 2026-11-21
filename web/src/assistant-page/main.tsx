import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "@/shared/styles.css";
import { AssistantPage } from "./AssistantPage";

// biome-ignore lint/style/noNonNullAssertion: assistant.html always has #root
createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <AssistantPage />
  </StrictMode>,
);
