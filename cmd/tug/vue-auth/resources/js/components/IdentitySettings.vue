<script setup lang="ts">
import { router } from '@inertiajs/vue3'
import { Link2, Trash2 } from '@lucide/vue'
import Heading from '@/components/Heading.vue'
import { Button } from '@/components/ui/button'
import { useLang } from '@/lib/lang'
import type { Pages, SharedProps } from '@/tug/pages'
import { route } from '@/tug/routes'

// The page says its own words in the request's language, and writes a
// date the way the language writes it, in the reader's own zone once the
// page is in their browser.
const { t, d } = useLang()
const day = (at: string) => d(at, { dateStyle: 'medium' })

// IdentitySettings lists the accounts the user logs in with somewhere
// else, links one more, and unlinks them, but the last way into an
// account with no password and no passkey. The handlers are in social.go.
const props = defineProps<Pages['Settings/Security'] & SharedProps>()

// An app with no provider set up has none of this.
const toLink = () => props.providers.filter((provider) => !props.identities.some((identity) => identity.provider === provider.name))
</script>

<template>
  <section v-if="providers.length > 0 || identities.length > 0" class="space-y-6">
    <Heading
      small
      :title="t('Accounts elsewhere')"
      :description="t('Log in with an account you have somewhere else: no password of ours to type, and no code.')"
    />
    <ul v-if="identities.length > 0" class="divide-y rounded-lg border">
      <li v-for="identity in identities" :key="identity.id" class="flex items-center gap-3 p-3">
        <Link2 class="size-4 shrink-0 text-muted-foreground" />
        <div class="min-w-0 flex-1 text-sm">
          <p class="truncate font-medium">{{ identity.label }}</p>
          <p class="text-muted-foreground">
            <template v-if="identity.email">{{ identity.email }}, </template>{{ t('linked :date', { date: day(identity.createdAt) }) }}{{ identity.lastUsedAt ? t(', last used :date', { date: day(identity.lastUsedAt) }) : t(', not used yet') }}
          </p>
        </div>
        <Button
          variant="ghost"
          size="icon"
          :aria-label="t('Unlink :provider', { provider: identity.label })"
          @click="router.delete(route('identities.destroy', { id: identity.id }), { preserveScroll: true })"
        >
          <Trash2 />
        </Button>
      </li>
    </ul>
    <div v-if="toLink().length > 0" class="flex flex-wrap gap-2">
      <Button v-for="provider in toLink()" :key="provider.name" as="a" variant="outline" :href="route('social.ask', { provider: provider.name })">
        {{ t('Link :provider', { provider: provider.label }) }}
      </Button>
    </div>
  </section>
</template>
