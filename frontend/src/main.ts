// 본 창의 진입점
import { mount } from "svelte";
import "$lib/styles/base.css";
import MainWindow from "./windows/MainWindow.svelte";

mount(MainWindow, { target: document.getElementById("app")! });
