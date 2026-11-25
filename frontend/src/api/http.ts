export async function readJson<T>(response: Response): Promise<T> {
  const contentType = response.headers.get('content-type') ?? ''
  if (!contentType.includes('application/json')) {
    throw new Error('Сервер вернул некорректный ответ. Обновите страницу и попробуйте ещё раз.')
  }

  try {
    return await response.json() as T
  } catch {
    throw new Error('Сервер вернул некорректный ответ. Обновите страницу и попробуйте ещё раз.')
  }
}
