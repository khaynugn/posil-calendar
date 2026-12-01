<!-- 목록 아래에 놓는 한 줄 입력. Enter 로 항목을 더한다 -->
<script lang="ts">
  import Icon from "./Icon.svelte";

  interface Props {
    placeholder: string;
    /** 더하기에 성공하면 true 를 돌려준다. 그때 칸을 비운다 */
    onadd: (text: string) => Promise<boolean>;
  }
  let { placeholder, onadd }: Props = $props();

  let text = $state("");
  let busy = false;

  async function onkeydown(e: KeyboardEvent) {
    // 한글 조합 중의 Enter 는 글자 확정이므로 넘긴다.
    if (e.key !== "Enter" || e.isComposing || busy) return;
    const value = text.trim();
    if (!value) return;
    busy = true;
    if (await onadd(value)) text = "";
    busy = false;
  }
</script>

<label class="add-line">
  <Icon name="plus" size={16} />
  <input bind:value={text} {onkeydown} {placeholder} autocomplete="off" spellcheck="false" />
</label>

<style>
  .add-line {
    display: flex;
    align-items: center;
    gap: 11px;
    height: 40px;
    color: var(--tx-3);
    cursor: text;
  }
  input {
    flex: 1;
    min-width: 0;
    border: 0;
    outline: 0;
    background: none;
    color: var(--tx);
  }
  input::placeholder {
    color: var(--tx-3);
  }
</style>
