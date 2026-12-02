import { router } from '@inertiajs/react'
import { Link2, Trash2 } from 'lucide-react'
import Heading from '@/components/heading'
import { Button } from '@/components/ui/button'
import { useLang } from '@/lib/lang'
import type { PageProps } from '@/tug/pages'
import { route } from '@/tug/routes'

// IdentitySettings lists the accounts the user logs in with somewhere
// else, links one more, and unlinks them, but the last way into an
// account with no password and no passkey. The handlers are in social.go.
export default function IdentitySettings({ identities, providers }: PageProps<'Settings/Security'>) {
  const { t, d } = useLang()
  // day is a date as the page shows it, in the page's own language, and in
  // the reader's own zone once the page is in their browser.
  const day = (at: string) => d(at, { dateStyle: 'medium' })

  // An app with no provider set up has none of this.
  if (providers.length === 0 && identities.length === 0) return null
  const toLink = providers.filter((provider) => !identities.some((identity) => identity.provider === provider.name))

  return (
    <section className="space-y-6">
      <Heading
        small
        title={t('Accounts elsewhere')}
        description={t('Log in with an account you have somewhere else: no password of ours to type, and no code.')}
      />
      {identities.length > 0 && (
        <ul className="divide-y rounded-lg border">
          {identities.map((identity) => (
            <li key={identity.id} className="flex items-center gap-3 p-3">
              <Link2 className="size-4 shrink-0 text-muted-foreground" />
              <div className="min-w-0 flex-1 text-sm">
                <p className="truncate font-medium">{identity.label}</p>
                <p className="text-muted-foreground">
                  {identity.email && `${identity.email}, `}
                  {t('linked :date', { date: day(identity.createdAt) })}
                  {identity.lastUsedAt ? t(', last used :date', { date: day(identity.lastUsedAt) }) : t(', not used yet')}
                </p>
              </div>
              <Button
                variant="ghost"
                size="icon"
                aria-label={t('Unlink :provider', { provider: identity.label })}
                onClick={() => router.delete(route('identities.destroy', { id: identity.id }), { preserveScroll: true })}
              >
                <Trash2 />
              </Button>
            </li>
          ))}
        </ul>
      )}
      {toLink.length > 0 && (
        <div className="flex flex-wrap gap-2">
          {toLink.map((provider) => (
            <Button key={provider.name} variant="outline" asChild>
              <a href={route('social.ask', { provider: provider.name })}>
                {t('Link :provider', { provider: provider.label })}
              </a>
            </Button>
          ))}
        </div>
      )}
    </section>
  )
}
