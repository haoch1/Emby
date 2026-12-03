<script lang="ts">
  import Button from './Button.svelte';
  import Modal from './Modal.svelte';

  let {
    open = $bindable(false),
    title,
    description,
    confirmLabel = '确认',
    cancelLabel = '取消',
    danger = false,
    busy = false,
    onConfirm,
    onCancel,
  }: {
    open?: boolean;
    title: string;
    description: string;
    confirmLabel?: string;
    cancelLabel?: string;
    danger?: boolean;
    busy?: boolean;
    onConfirm: () => void;
    onCancel?: () => void;
  } = $props();

  function cancel() {
    if (busy) return;
    open = false;
    onCancel?.();
  }
</script>

<Modal
  bind:open
  {title}
  size="sm"
  onOpenChange={(next) => {
    if (!next && busy) {
      open = true;
      return;
    }
    if (!next) onCancel?.();
  }}
>
  <p class="confirm-desc">{description}</p>
  {#snippet footer()}
    <Button variant="subtle" disabled={busy} onclick={cancel}>{cancelLabel}</Button>
    <Button
      variant={danger ? 'danger' : 'primary'}
      loading={busy}
      onclick={onConfirm}
    >
      {confirmLabel}
    </Button>
  {/snippet}
</Modal>

<style>
  .confirm-desc {
    font-size: 13px;
    color: var(--ink-2);
    line-height: 1.6;
  }
</style>
