import "@fontsource-variable/sofia-sans/wght.css";
import "@fontsource-variable/sofia-sans-extra-condensed/wght.css";
import "./app.css";
import { mount } from "svelte";
import App from "./App.svelte";

export default mount(App, { target: document.getElementById("app")! });
