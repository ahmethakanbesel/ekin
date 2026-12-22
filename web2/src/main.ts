import "@fontsource-variable/geist/wght.css"
import "@fontsource-variable/geist-mono/wght.css"
import "./app.css"
import { mount } from "svelte"
import App from "./App.svelte"
import { initTheme } from "@/lib/theme.svelte"

initTheme()
mount(App, { target: document.getElementById("app")! })
