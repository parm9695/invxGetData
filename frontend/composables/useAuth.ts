import { useSupabaseClient, useSupabaseUser } from '#imports'

type GetTokenOptions = {
  forceRefresh?: boolean
}

export const useAuth = () => {
  const supabase = useSupabaseClient()
  const user = useSupabaseUser()

  const signIn = async (email: string, password: string) => {
    const { error } = await supabase.auth.signInWithPassword({ email, password })
    if (error) throw error
  }

  const signOut = async () => {
    await supabase.auth.signOut()
    await navigateTo('/login')
  }

  const changePassword = async (currentPassword: string, newPassword: string) => {
    const email = user.value?.email
    if (!email) {
      throw new Error('Authenticated user email is unavailable')
    }

    const { error: reauthError } = await supabase.auth.signInWithPassword({
      email,
      password: currentPassword,
    })
    if (reauthError) {
      throw reauthError
    }

    const { error: updateError } = await supabase.auth.updateUser({
      password: newPassword,
    })
    if (updateError) {
      throw updateError
    }
  }

  const getToken = async (options: GetTokenOptions = {}): Promise<string> => {
    const { data, error } = await supabase.auth.getSession()
    if (error) {
      throw error
    }

    let session = data.session
    if (!session) {
      return ''
    }

    const expiresAtMs = session.expires_at ? session.expires_at * 1000 : 0
    const shouldRefresh =
      options.forceRefresh ||
      !session.access_token ||
      (expiresAtMs > 0 && expiresAtMs - Date.now() < 60_000)

    if (shouldRefresh && session.refresh_token) {
      const { data: refreshed, error: refreshError } = await supabase.auth.refreshSession()
      if (refreshError) {
        throw refreshError
      }

      session = refreshed.session
    }

    return session?.access_token ?? ''
  }

  return { user, signIn, signOut, changePassword, getToken }
}
