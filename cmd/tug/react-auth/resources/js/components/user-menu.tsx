import { Link } from '@inertiajs/react'
import { LogOut, Settings } from 'lucide-react'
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

// UserMenu is who's logged in, in the header, and what's theirs to do:
// their settings, and logging out.
export default function UserMenu({ user }: { user: User }) {
  const { t, dir } = useLang()

  // Not modal: a menu leaves the page as it is, where a modal one hides it
  // from a screen reader while its links can still be focused.
  return (
    <DropdownMenu dir={dir} modal={false}>
      <DropdownMenuTrigger asChild>
        {/* Named by what it shows, the user's name, then what it is, as a
            label that isn't the text on the button fails those who say what
            they see to click it. The avatar is the name again, in pictures. */}
        <Button variant="ghost" className="h-9 gap-2 px-2">
          {/* A new photo, or none, is a new avatar: one keeps the image it loaded. */}
          <Avatar key={user.photo} className="size-7" aria-hidden>
            {user.photo && <AvatarImage src={user.photo} alt="" />}
            <AvatarFallback className="text-xs font-medium">{initials(user.name)}</AvatarFallback>
          </Avatar>
          <span className="hidden max-w-40 truncate sm:inline">{user.name}</span>
          <span className="sr-only">{t('Your account')}</span>
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-60">
        <DropdownMenuLabel className="grid font-normal">
          <span className="truncate font-medium">{user.name}</span>
          <span className="truncate text-xs text-muted-foreground">{user.email}</span>
        </DropdownMenuLabel>
        <DropdownMenuSeparator />
        <DropdownMenuItem asChild>
          <Link href={route('profile.edit')} className="w-full cursor-pointer">
            <Settings /> {t('Settings')}
          </Link>
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem asChild>
          <Link href={route('logout')} method="post" as="button" className="w-full cursor-pointer">
            <LogOut /> {t('Log out')}
          </Link>
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
