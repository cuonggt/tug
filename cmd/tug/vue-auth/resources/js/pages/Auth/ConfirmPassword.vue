<script setup lang="ts">
import { createForm, Head, router, usePage } from '@inertiajs/vue3'
import { KeyRound, LoaderCircle } from '@lucide/vue'
import { onMounted, ref } from 'vue'
import InputError from '@/components/InputError.vue'
import PasswordInput from '@/components/PasswordInput.vue'
import SocialButtons from '@/components/SocialButtons.vue'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { useLang } from '@/lib/lang'
import { vFocus } from '@/lib/focus'
import { dismissed, getPasskey, optionsFrom, passkeysWork } from '@/lib/passkeys'
  import { text } from '@/tug/lang'
import type { Pages, SharedProps } from '@/tug/pages'
import { form, route, type Inputs } from '@/tug/routes'

// The page says its own words in the request's language.
const { t } = useLang()

// ConfirmPassword asks for the password again before the settings that
// could hand the account to someone else: passwordConfirmed in auth.go
// sends users here when they last typed it over three hours ago. One of
// their passkeys says it's them as well, as does getting into an account
// they've linked somewhere else again, and those alone for an account with
// no password.
defineOptions({
  layout: {
    title: text("Confirm it's you"),
    description: text("You're on your way to your account's settings, which ask for your password or a passkey once in a while."),
  },
})
const props = defineProps<Pages['Auth/ConfirmPassword'] & SharedProps>()
const page = usePage()
const works = ref(false)
const failure = ref<string>()
onMounted(() => (works.value = passkeysWork()))

const withPasskey = async () => {
  failure.value = undefined
  try {
    const options = await optionsFrom(route('password.confirm.passkey.options'))
    if (options) router.post(route('password.confirm.passkey'), { credential: await getPasskey(options) })
  } catch (err) {
    if (!dismissed(err))
      failure.value = props.password
        ? "Your browser didn't use a passkey: try again, or type your password."
        : "Your browser didn't use a passkey: try again."
  }
}

// The form, typed by its route's input, as tug gen writes it from the Go:
// its errors are the fields it sends.
const ConfirmForm = createForm<Inputs['password.confirm.store']>()
</script>

<template>
  <Head :title="t('Confirm it\'s you')" />
  <ConfirmForm
    v-if="password"
    v-slot="{ errors, processing }"
    :action="form('password.confirm.store')"
    reset-on-error
    class="flex flex-col gap-6"
  >
    <div class="grid gap-2">
      <Label for="password">{{ t('Password') }}</Label>
      <PasswordInput id="password" v-focus name="password" autocomplete="current-password" required />
      <InputError :message="errors.password" />
    </div>
    <Button type="submit" class="w-full" :disabled="processing"><LoaderCircle v-if="processing" class="animate-spin" />{{ t('Confirm') }}</Button>
  </ConfirmForm>
  <div v-if="passkeys && works" :class="password ? 'mt-4 grid gap-2' : 'grid gap-2'">
    <Button type="button" :variant="password ? 'outline' : 'default'" class="w-full" @click="withPasskey"><KeyRound />{{ t('Use a passkey') }}</Button>
    <InputError :message="page.props.errors.passkey ?? failure" />
  </div>
  <SocialButtons :providers="props.providers" />
</template>
