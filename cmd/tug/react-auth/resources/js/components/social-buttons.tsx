import { Button } from '@/components/ui/button'
import { useLang } from '@/lib/lang'
import type { SocialProvider } from '@/tug/pages'
import { route } from '@/tug/routes'

// SocialButtons offer the providers the app is set up with, a button each
// that logs in with that account, or, for a user who's logged in,
// confirms it's them: socialAsk in social.go. They're plain links, not
// visits of Inertia's, since the browser leaves the app for the
// provider's own page. An app with no provider shows nothing.
export default function SocialButtons({ providers }: { providers: SocialProvider[] }) {
  const { t } = useLang()

  if (providers.length === 0) return null
  return (
    <div className="mt-4 grid gap-2">
      {providers.map((provider) => (
        <Button key={provider.name} variant="outline" className="w-full" asChild>
          <a href={route('social.ask', { provider: provider.name })}>
            {t('Continue with :provider', { provider: provider.label })}
          </a>
        </Button>
      ))}
    </div>
  )
}
