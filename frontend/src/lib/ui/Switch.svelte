<!-- 켜고 끄는 스위치 -->
<script lang="ts">
  interface Props {
    checked: boolean;
    /** 무엇을 켜고 끄는지 (화면에는 안 보이고 화면 읽기 프로그램이 읽는다) */
    label: string;
    /** 바꾸려는 값을 받는다. false(또는 false 로 끝나는 Promise)를 돌려주면 바꾸지 못한 것으로 보고 스위치를 되돌린다 */
    onchange: (checked: boolean) => unknown;
  }
  let { checked, label, onchange }: Props = $props();

  async function toggle(e: Event & { currentTarget: HTMLInputElement }) {
    const input = e.currentTarget;
    if ((await onchange(input.checked)) === false) input.checked = checked;
  }
</script>

<input type="checkbox" role="switch" class="switch" aria-label={label} {checked} onchange={toggle} />

<style>
  .switch {
    appearance: none;
    flex: none;
    position: relative;
    width: 38px;
    height: 22px;
    margin: 0;
    border-radius: 99px;
    background: var(--switch-off);
    cursor: pointer;
    /* 켜고 끌 때 바탕색과 손잡이가 함께 서서히 움직인다 (왼쪽 메뉴 좁히기와 같은 빠르기) */
    transition: background-color var(--slide);
  }
  .switch::after {
    content: "";
    position: absolute;
    top: 2px;
    left: 2px;
    width: 18px;
    height: 18px;
    border-radius: 50%;
    background: #fff;
    box-shadow: 0 1px 2px rgb(0 0 0 / 0.25);
    transition: transform var(--slide);
  }
  .switch:checked {
    background: var(--green);
  }
  .switch:checked::after {
    transform: translateX(16px);
  }
  .switch:focus-visible {
    outline: 2px solid var(--ac);
    outline-offset: 2px;
  }
</style>
