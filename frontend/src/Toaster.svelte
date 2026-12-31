<script>
  let message = $state('')
  let timer

  // Every error from api() that nothing catches ends up here.
  function show(event) {
    message = event.reason.message
    clearTimeout(timer)
    timer = setTimeout(() => (message = ''), 5000)
  }
</script>

<svelte:window onunhandledrejection={show} />

<div role="alert">
  {#if message}
    <p>{message}</p>
  {/if}
</div>

<style>
  p {
    position: fixed;
    top: 16px;
    right: 16px;
    max-width: 440px;
    margin: 0;
    padding: 10px 16px;
    border: 1px solid var(--border);
    border-radius: var(--corner);
    background: var(--menu);
    color: var(--warning);
    overflow-wrap: anywhere;
  }
</style>
