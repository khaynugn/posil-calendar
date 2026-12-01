// 빠른 입력 창의 진입점
import { mount } from "svelte";
import "$lib/styles/base.css";
import QuickWindow from "./windows/QuickWindow.svelte";

mount(QuickWindow, { target: document.getElementById("app")! });
