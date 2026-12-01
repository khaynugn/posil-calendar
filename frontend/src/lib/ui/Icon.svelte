<script lang="ts">
  import { ICON_PATHS, type IconName } from "./icons";

  interface Props {
    name: IconName;
    size?: number;
    /** 선 대신 면을 칠한다 (재생 모양 등) */
    filled?: boolean;
    strokeWidth?: number;
  }
  let { name, size = 17, filled = false, strokeWidth = 1.7 }: Props = $props();
</script>

<svg
  width={size}
  height={size}
  viewBox="0 0 24 24"
  fill={filled ? "currentColor" : "none"}
  stroke="currentColor"
  stroke-width={strokeWidth}
  stroke-linecap="round"
  stroke-linejoin="round"
  aria-hidden="true"
>
  <path d={ICON_PATHS[name]} />
</svg>

<style>
  svg {
    flex: none;
    display: block;
  }
</style>
