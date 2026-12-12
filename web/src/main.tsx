import React from "react";
import ReactDOM from "react-dom/client";
import App from "./App.tsx";
import "./index.css";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";

const queryClient = new QueryClient();

// Old builds persisted the IP lookup result in this app's query cache.
try {
  window.localStorage.removeItem("REACT_QUERY_OFFLINE_CACHE");
} catch {
  // Storage can be unavailable in private browsing.
}

ReactDOM.createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <QueryClientProvider client={queryClient}>
      <App />
    </QueryClientProvider>
  </React.StrictMode>
);
