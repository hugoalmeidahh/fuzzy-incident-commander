import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { Provider } from "react-redux";
import { AppRouter } from "./router";
import { store } from "./store";
import { applyPolyfills, defineCustomElements } from "blip-ds/loader";

applyPolyfills().then(() => {
  defineCustomElements();
});

store.dispatch({ type: "auth/initializeAuth" });

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <Provider store={store}>
      <AppRouter />
    </Provider>
  </StrictMode>
);
