import { Form, Head } from '@inertiajs/react'
import { KeyRound, LoaderCircle, LockKeyhole } from 'lucide-react'
import { useEffect, useState } from 'react'
import InputError from '@/components/input-error'
import PasswordInput from '@/components/password-input'
import SocialButtons from '@/components/social-buttons'
import TextLink from '@/components/text-link'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { useLang } from '@/lib/lang'
import { passkeysWork } from '@/lib/passkeys'
import { text } from '@/tug/lang'
import type { PageProps } from '@/tug/pages'
import { form, route, type Inputs } from '@/tug/routes'

// Register checks each field with the server as it's left, as BindValid in
// auth.go answers: a taken email shows before the form is sent. Where the
// browser makes passkeys, the account can have one in place of a password:
// the form sends the name and the email alone, and registerWithPasskey in
// passkeys.go mails a link, whose page makes the passkey and the account.
export default function Register({ providers }: PageProps<'Auth/Register'>) {
  const { t } = useLang()

  // Known once the page is in the browser, so the server's HTML is the same.
  const [works, setWorks] = useState(false)
  const [withPasskey, setWithPasskey] = useState(false)
  useEffect(() => setWorks(passkeysWork()), [])

  return (
    <>
      <Head title={t('Register')} />
      <Form<Inputs['register.store']>
        action={withPasskey ? form('register.passkey') : form('register.store')}
        resetOnError={['password', 'password_confirmation']}
        validationTimeout={300}
        className="flex flex-col gap-6"
      >
        {({ errors, processing, validate, invalid }) => (
          <>
            <div className="grid gap-2">
              <Label htmlFor="name">{t('Name')}</Label>
              <Input
                id="name"
                name="name"
                autoComplete="name"
                required
                autoFocus
                aria-invalid={invalid('name')}
                onBlur={() => validate('name')}
              />
              <InputError message={errors.name} />
            </div>
            <div className="grid gap-2">
              <Label htmlFor="email">{t('Email')}</Label>
              <Input
                id="email"
                name="email"
                type="email"
                autoComplete="email"
                placeholder="you@example.com"
                required
                aria-invalid={invalid('email')}
                onBlur={() => validate('email')}
              />
              <InputError message={errors.email} />
            </div>
            {withPasskey ? (
              <p className="text-sm text-muted-foreground">
                {t("We'll mail you a link: it makes your passkey, and your account with it, with no password.")}
              </p>
            ) : (
              <>
                <div className="grid gap-2">
                  <Label htmlFor="password">{t('Password')}</Label>
                  <PasswordInput
                    id="password"
                    name="password"
                    autoComplete="new-password"
                    required
                    aria-invalid={invalid('password')}
                    onBlur={() => validate('password')}
                  />
                  <InputError message={errors.password} />
                </div>
                <div className="grid gap-2">
                  <Label htmlFor="password_confirmation">{t('Password again')}</Label>
                  <PasswordInput
                    id="password_confirmation"
                    name="password_confirmation"
                    autoComplete="new-password"
                    required
                    aria-invalid={invalid('password_confirmation')}
                    onBlur={() => validate('password_confirmation')}
                  />
                  <InputError message={errors.password_confirmation} />
                </div>
              </>
            )}
            <Button type="submit" className="w-full" disabled={processing}>
              {processing && <LoaderCircle className="animate-spin" />}
              {withPasskey ? t('Mail me a link') : t('Register')}
            </Button>
          </>
        )}
      </Form>
      {works && (
        <Button type="button" variant="outline" className="mt-4 w-full" onClick={() => setWithPasskey(!withPasskey)}>
          {withPasskey ? <LockKeyhole /> : <KeyRound />}
          {withPasskey ? t('Use a password instead') : t('Use a passkey instead')}
        </Button>
      )}
      <SocialButtons providers={providers} />
      <p className="mt-6 text-center text-sm text-muted-foreground">
        {t('Have an account?')} <TextLink href={route('login')}>{t('Log in')}</TextLink>
      </p>
    </>
  )
}

Register.layout = {
  title: text('Make an account'),
  description: text('Your name, your email, and a password of 8 characters or more, or a passkey.'),
}
