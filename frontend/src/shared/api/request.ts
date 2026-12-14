export async function request(url: string, init?: RequestInit): Promise<Response> {
    let response: Response;
    try {
        response = await fetch(url, init);
    } catch {
        throw new Error('Нет связи с сервером. Попробуйте ещё раз');
    }

    if (!response.ok) {
        const body = await response.json().catch(() => undefined) as { error?: string } | undefined;
        throw new Error(body?.error || 'Не удалось выполнить запрос. Попробуйте ещё раз');
    }

    return response;
}
