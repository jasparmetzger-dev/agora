import "@fontsource-variable/commissioner";
import "./style.css";
import { Api } from "./api";
import { startApp } from "./app";

startApp(document.querySelector<HTMLElement>("#app")!, new Api());
