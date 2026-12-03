<script lang="ts">
  import { Dialog } from 'bits-ui';
  import type { Snippet } from 'svelte';
  import Icon from './Icon.svelte';
  import IconButton from './IconButton.svelte';

  let {
    open = $bindable(false),
    onOpenChange,
    title,
    subtitle = '',
    size = 'md',
    closeLabel = '关闭窗口',
    headerLeading,
    headerActions,
    footer,
    children,
    onCloseAutoFocus,
  }: {
    open?: boolean;
    onOpenChange?: (open: boolean) => void;
    title: string;
    subtitle?: string;
    size?: 'sm' | 'md' | 'lg' | 'xl';
    closeLabel?: string;
    headerLeading?: Snippet;
    headerActions?: Snippet;
    footer?: Snippet;
    children: Snippet;
    onCloseAutoFocus?: (event: Event) => void;
  } = $props();
</script>

<Dialog.Root
  bind:open
  onOpenChange={(next) => {
    onOpenChange?.(next);
  }}
>
  <Dialog.Portal>
    <Dialog.Overlay class="emby-dialog-scrim" />
    <Dialog.Content class={`emby-dialog size-${size}`} {onCloseAutoFocus}>
      <header class="ui-modal-head">
        <div class="ui-modal-title-group">
          {#if headerLeading}
            {@render headerLeading()}
          {/if}
          <div class="ui-modal-titles">
            <Dialog.Title class="ui-modal-title">{title}</Dialog.Title>
            {#if subtitle}
              <p class="ui-modal-sub">{subtitle}</p>
            {/if}
          </div>
        </div>
        <div class="ui-modal-actions">
          {#if headerActions}
            {@render headerActions()}
          {/if}
          <IconButton label={closeLabel} size={30} onclick={() => { open = false; onOpenChange?.(false); }}>
            <Icon name="x" size={14} />
          </IconButton>
        </div>
      </header>

      <div class="ui-modal-body app-scroll">
        {@render children()}
      </div>

      {#if footer}
        <footer class="ui-modal-foot">
          {@render footer()}
        </footer>
      {/if}
    </Dialog.Content>
  </Dialog.Portal>
</Dialog.Root>

<style>
  .ui-modal-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 18px 22px 14px;
    border-bottom: 1px solid var(--separator);
    flex-shrink: 0;
  }

  .ui-modal-title-group {
    display: flex;
    align-items: center;
    gap: 10px;
    min-width: 0;
  }

  .ui-modal-titles {
    min-width: 0;
  }

  :global(.ui-modal-title) {
    font-size: 16px;
    font-weight: 700;
    letter-spacing: -0.02em;
    color: var(--ink-1);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .ui-modal-sub {
    margin-top: 2px;
    font-size: 12px;
    color: var(--ink-2);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .ui-modal-actions {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    flex-shrink: 0;
  }

  .ui-modal-body {
    padding: 18px 22px 22px;
    min-height: 0;
    flex: 1;
  }

  .ui-modal-foot {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 8px;
    padding: 14px 22px 18px;
    border-top: 1px solid var(--separator);
    flex-shrink: 0;
  }
</style>
