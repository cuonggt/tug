<script lang="ts">
  import { router } from '@inertiajs/svelte'
  import Link2 from '@lucide/svelte/icons/link-2'
  import Trash2 from '@lucide/svelte/icons/trash-2'
  import Heading from '@/components/Heading.svelte'
  import { Button } from '@/components/ui/button'
  import { useLang } from '@/lib/lang'
  import type { PageProps } from '@/tug/pages'
  import { route } from '@/tug/routes'

  // The page says its own words in the request's language, and writes a
  // date the way the language writes it, in the reader's own zone once the
  // page is in their browser.
  const { t, d } = useLang()
  const day = (at: string) => d(at, { dateStyle: 'medium' })

  // IdentitySettings lists the accounts the user logs in with somewhere
  // else, links one more, and unlinks them, but the last way into an
  // account with no password and no passkey. The handlers are in
  // social.go.
  let { identities, providers }: PageProps<'Settings/Security'> = $props()

  // An app with no provider set up has none of this.
  const toLink = $derived(providers.filter((provider) => !identities.some((identity) => identity.provider === provider.name)))
</script>

{#if providers.length > 0 || identities.length > 0}
  <section class="space-y-6">
    <Heading
      small
      title={t('Accounts elsewhere')}
      description={t('Log in with an account you have somewhere else: no password of ours to type, and no code.')}
    />
    {#if identities.length > 0}
      <ul class="divide-y rounded-lg border">
        {#each identities as identity (identity.id)}
          <li class="flex items-center gap-3 p-3">
            <Link2 class="size-4 shrink-0 text-muted-foreground" />
            <div class="min-w-0 flex-1 text-sm">
              <p class="truncate font-medium">{identity.label}</p>
              <p class="text-muted-foreground">
                {identity.email ? `${identity.email}, ` : ''}{t('linked :date', { date: day(identity.createdAt) })}{identity.lastUsedAt
                  ? t(', last used :date', { date: day(identity.lastUsedAt) })
                  : t(', not used yet')}
              </p>
            </div>
            <Button
              variant="ghost"
              size="icon"
              aria-label={t('Unlink :provider', { provider: identity.label })}
              onclick={() => router.delete(route('identities.destroy', { id: identity.id }), { preserveScroll: true })}
            >
              <Trash2 />
            </Button>
          </li>
        {/each}
      </ul>
    {/if}
    {#if toLink.length > 0}
      <div class="flex flex-wrap gap-2">
        {#each toLink as provider (provider.name)}
          <Button href={route('social.ask', { provider: provider.name })} variant="outline">
            {t('Link :provider', { provider: provider.label })}
          </Button>
        {/each}
      </div>
    {/if}
  </section>
{/if}
