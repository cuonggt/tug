<script lang="ts">
  import { Button } from '@/components/ui/button'
  import { useLang } from '@/lib/lang'
  import type { SocialProvider } from '@/tug/pages'
  import { route } from '@/tug/routes'

  // The page says its own words in the request's language.
  const { t } = useLang()

  // SocialButtons offer the providers the app is set up with, a button
  // each that logs in with that account, or, for a user who's logged in,
  // confirms it's them: socialAsk in social.go. They're plain links, not
  // visits of Inertia's, since the browser leaves the app for the
  // provider's own page. An app with no provider shows nothing.
  let { providers }: { providers: SocialProvider[] } = $props()
</script>

{#if providers.length > 0}
  <div class="mt-4 grid gap-2">
    {#each providers as provider (provider.name)}
      <Button href={route('social.ask', { provider: provider.name })} variant="outline" class="w-full">
        {t('Continue with :provider', { provider: provider.label })}
      </Button>
    {/each}
  </div>
{/if}
