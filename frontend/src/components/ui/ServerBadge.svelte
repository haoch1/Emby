<script lang="ts">
  let { name, type = 'emby', size = 24, inverted = false }: {
    name: string;
    type?: string;
    size?: number;
    inverted?: boolean;
  } = $props();

  const id = $props.id();
  let jellyfin = $derived(type?.toLowerCase() === 'jellyfin');
</script>

<svg class="server-badge" class:inverted width={size} height={size} viewBox="0 0 24 24" aria-hidden="true">
  <title>{name}</title>
  {#if jellyfin}
    <defs>
      <linearGradient {id} x2="100%" y2="100%">
        <stop stop-color="#AA5CC3" />
        <stop offset="1" stop-color="#00A4DC" />
      </linearGradient>
    </defs>
    <path d="M12 .002C8.826.002-1.398 18.537.16 21.666c1.56 3.129 22.14 3.094 23.682 0C25.384 18.573 15.177 0 12 0zm7.76 18.949c-1.008 2.028-14.493 2.05-15.514 0C3.224 16.9 9.92 4.755 12.003 4.755c2.081 0 8.77 12.166 7.759 14.196zM12 9.198c-1.054 0-4.446 6.15-3.93 7.189.518 1.04 7.348 1.027 7.86 0 .511-1.027-2.874-7.19-3.93-7.19z"
      fill={'url(#' + id + ')'} />
  {:else}
    <path d="M11.041 0c-.007 0-1.498 1.484-3.313 3.299L4.426 6.601l.554.556.555.554-2.768 2.768L0 13.246l3.297 3.297 3.297 3.299.558-.559.557-.559 2.764 2.764L13.237 24l3.302-3.301 3.301-3.301-.557-.557-.556-.557 2.637-2.637L24 11.01l-3.3-3.299-3.302-3.3-.555.555-.555.554-2.62-2.62C12.226 1.46 11.048 0 11.041 0z"
      fill="#52B54B" />
    <path d="M9.423 7.646l7.523 4.343-7.523 4.345z" fill="#FFFFFF" />
  {/if}
</svg>

<style>
  .server-badge {
    display: block;
    flex: none;
    border-radius: 0;
    box-shadow: none;
  }
</style>
