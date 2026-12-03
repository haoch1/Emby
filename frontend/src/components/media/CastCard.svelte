<script lang="ts">
  import type { PersonInfo } from '../../lib/api/types';
  import { localizePersonRole } from '../../lib/utils/format';

  let {
    person,
    onclick,
  }: {
    person: PersonInfo;
    onclick?: (person: PersonInfo) => void;
  } = $props();

  let failedUrl = $state('');
  let roleLabel = $derived(localizePersonRole(person));
</script>

{#snippet portrait()}
  <div class="cast-portrait">
    {#if person.primaryImageUrl && person.primaryImageUrl !== failedUrl}
      <img
        src={person.primaryImageUrl}
        alt=""
        loading="lazy"
        decoding="async"
        onerror={() => (failedUrl = person.primaryImageUrl ?? '')}
      />
    {:else}
      <div class="cast-silhouette" aria-hidden="true">
        <svg viewBox="0 0 92 120" width="92" height="120">
          <circle cx="46" cy="44" r="17" fill="currentColor" opacity="0.28" />
          <path d="M 16 116 C 19 86, 31 74, 46 74 C 61 74, 73 86, 76 116 Z" fill="currentColor" opacity="0.24" />
        </svg>
      </div>
    {/if}
  </div>

  <div class="cast-name" title={person.name}>{person.name}</div>
  <div class="cast-role" title={roleLabel}>{roleLabel}</div>
{/snippet}

{#if onclick && person.id}
  <button type="button" class="cast-card clickable" onclick={() => onclick?.(person)}>{@render portrait()}</button>
{:else}
  <figure class="cast-card">{@render portrait()}</figure>
{/if}

<style>
  .cast-card:focus-visible { outline: 1.5px solid var(--focus-border); outline-offset: 2px; border-radius: var(--radius-cast); }
  @media (prefers-reduced-motion: reduce) {
    .cast-card, .cast-card img, .cast-portrait { transition: none; }
  }
  .cast-card {
    display: flex;
    flex-direction: column;
    align-items: center;
    width: 100px;
    flex-shrink: 0;
    text-align: center;
    cursor: default;
  }

  .cast-card.clickable {
    cursor: pointer;
  }

  .cast-portrait {
    width: 100px;
    height: 132px;
    border-radius: var(--radius-cast);
    overflow: hidden;
    background: var(--surface);
    border: 0;
    box-shadow: var(--media-shadow);
    transform: translateZ(0);
    transition:
      transform 220ms var(--ease-spring),
      box-shadow 220ms var(--ease-out);
  }

  .cast-card.clickable:hover .cast-portrait {
    transform: translateY(-2px);
    box-shadow: var(--media-shadow-hover);
  }

  .cast-portrait img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    object-position: top center;
    transition: transform 420ms var(--ease-out);
  }

  .cast-card.clickable:hover img { transform: scale(1.04); }
  .cast-card.clickable:active .cast-portrait { transform: scale(0.97); }

  .cast-silhouette {
    width: 100%;
    height: 100%;
    display: grid;
    place-items: center;
    color: var(--ink-2);
    background: linear-gradient(160deg, var(--surface-strong) 0%, var(--field-bg) 100%);
  }

  .cast-name {
    margin-top: 7px;
    width: 100px;
    font-size: 12.5px;
    font-weight: 650;
    color: var(--ink-1);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .cast-role {
    margin-top: 1px;
    width: 100px;
    font-size: 11.5px;
    color: var(--ink-2);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
</style>
