import { mount } from "svelte";
import "./app.css";
import App from "./App.svelte";

mount(App, { target: document.getElementById("app")! });

// Inspection hook for the automated UI checks (headless Chrome over CDP).
import { app } from "$lib/state.svelte";
(window as unknown as { gguix: typeof app }).gguix = app;
