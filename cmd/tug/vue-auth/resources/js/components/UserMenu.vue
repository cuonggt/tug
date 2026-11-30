<script setup lang="ts">
import { Link } from '@inertiajs/vue3'
import { LogOut, Settings } from '@lucide/vue'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { useLang } from '@/lib/lang'
import { initials } from '@/lib/utils'
import type { User } from '@/tug/pages'
import { route } from '@/tug/routes'

// The page says its own words in the request's language.
const { t, dir } = useLang()

// UserMenu is who's logged in, in the header, and what's theirs to do:
// their settings, and logging out.
defineProps<{ user: User }>()
</script>

<template>
  <!-- Not modal: a menu leaves the page as it is, where a modal one hides it
       from a screen reader while its links can still be focused. -->
  <DropdownMenu :dir="dir" :modal="false">
    <DropdownMenuTrigger as-child>
      <!-- Named by what it shows, the user's name, then what it is, as a
           label that isn't the text on the button fails those who say what
           they see to click it. The avatar is the name again, in pictures. -->
      <Button variant="ghost" class="h-9 gap-2 px-2">
        <!-- A new photo, or none, is a new avatar: one keeps the image it loaded. -->
        <Avatar :key="user.photo ?? ''" class="size-7" aria-hidden="true">
          <AvatarImage v-if="user.photo" :src="user.photo" alt="" />
          <AvatarFallback class="text-xs font-medium">{{ initials(user.name) }}</AvatarFallback>
        </Avatar>
        <span class="hidden max-w-40 truncate sm:inline">{{ user.name }}</span>
        <span class="sr-only">{{ t('Your account') }}</span>
      </Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end" class="w-60">
      <DropdownMenuLabel class="grid font-normal">
        <span class="truncate font-medium">{{ user.name }}</span>
        <span class="truncate text-xs text-muted-foreground">{{ user.email }}</span>
      </DropdownMenuLabel>
      <DropdownMenuSeparator />
      <DropdownMenuItem as-child>
        <Link :href="route('profile.edit')" class="w-full cursor-pointer"><Settings /> {{ t('Settings') }}</Link>
      </DropdownMenuItem>
      <DropdownMenuSeparator />
      <DropdownMenuItem as-child>
        <Link :href="route('logout')" method="post" as="button" class="w-full cursor-pointer"><LogOut /> {{ t('Log out') }}</Link>
      </DropdownMenuItem>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
