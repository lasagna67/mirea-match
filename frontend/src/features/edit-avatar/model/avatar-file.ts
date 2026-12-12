export const avatarMimeTypes = ['image/jpeg', 'image/png', 'image/webp']
export const maxAvatarBytes = 10 * 1024 * 1024

export function validateAvatarFile(file: File) {
  if (!avatarMimeTypes.includes(file.type)) return 'Выберите изображение JPEG, PNG или WebP.'
  if (file.size === 0) return 'Файл пуст.'
  if (file.size > maxAvatarBytes) return 'Размер фотографии не должен превышать 10 МиБ.'
}
