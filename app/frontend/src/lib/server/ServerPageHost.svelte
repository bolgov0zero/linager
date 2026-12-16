<script module lang="ts">
  // counts the pages that took the window to their server: the last one owns it
  let owner = 0;
</script>

<script lang="ts">
  import { onDestroy } from 'svelte';
  import { getActiveServer, setActiveServer } from '../api';
  import { splitId } from '../fleet';
  import { focusMe } from '../me.svelte';
  import { servers } from '../servers.svelte';
  import ServerPage from './ServerPage.svelte';

  // The page of a device in the main window. The id of a device in the lists carries its Linager server ("<profile>~<id>"): the page is the
  // one of that server, so the calls of the page and the rights it shows are the server's while it is open; the one the window was on is
  // back when the page is left.
  let { id, tab, nativeWindows }: { id: string; tab: string; nativeWindows: boolean } = $props();

  // svelte-ignore state_referenced_locally
  const at = splitId(id);
  const was = servers.current;
  const mine = at.server ? ++owner : owner;
  if (at.server) {
    setActiveServer(at.server);
    focusMe(at.server);
  }
  onDestroy(() => {
    // The page below still tears itself down (its timers and streams stop): the window goes back to its server after that, not before.
    // Another page of a device may have taken the window over by then (of the same server too): then it is left as it is.
    setTimeout(() => {
      if (!at.server || mine !== owner || getActiveServer() !== at.server) return;
      setActiveServer(was);
      focusMe(was);
    }, 0);
  });
</script>

<ServerPage id={at.id} address={id} {tab} {nativeWindows} />
