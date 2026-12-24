import type { Problem } from '../api/client';

export function explanation(code: Problem) {
  switch (code) {
    case 'unreadable_label':
      return 'Найдите на упаковке «Состав» или Ingredients и снимите список крупно, без бликов. Описания шампуня и способа применения недостаточно. Проверку не списали.';
    case 'invalid_photo':
    case 'payload_too_large':
      return 'Не удалось разобрать фото. Поднесите камеру ближе и переснимите весь список без бликов.';
    case 'operation_busy':
      return 'Другая проверка ещё идёт. Дождитесь её завершения.';
    case 'processing_failed':
      return 'Сервис прервал обработку. Проверку не списали. Можно попробовать ещё раз.';
    case 'provider_unavailable':
      return 'Сервис анализа временно недоступен. Проверку не списали.';
    case 'capacity_full':
      return 'Сейчас много проверок. Попробуйте чуть позже. Ваш остаток не изменился.';
    case 'analysis_invalid':
      return 'Не удалось подтвердить выводы по этикетке. Проверку не списали.';
    case 'login_required':
      return 'Войдите в профиль, чтобы проверить состав.';
    case 'limit_exhausted':
      return 'Бесплатные и оплаченные проверки закончились.';
    case 'invalid_profile':
    case 'changed':
      return 'Проверьте актуальные предпочтения и бюджет в профиле.';
    case 'unknown_outcome':
      return 'Пока неизвестно, завершилась ли проверка. Уточните статус без повторной отправки.';
    case 'cookie':
    case 'session_required':
      return 'Не удалось найти ваши проверки. Войдите снова.';
    case 'result_not_found':
      return 'Результат недоступен. Его можно открыть в течение 24 часов после проверки.';
    case 'common_unavailable':
      return 'Разбор недоступен. Обновить оценку по прежнему составу не получится.';
    case 'request_timeout':
    case 'timeout':
      return 'Ответ не пришёл вовремя. Если фото было отправлено, результат может быть готов позже.';
    case 'unsupported':
      return 'Проверка состава пока недоступна. Попробуйте позже.';
    case 'offline':
      return 'Нет подключения к сети. Продолжите, когда появится интернет.';
    case 'network':
      return 'Соединение прервалось. Проверьте подключение к интернету.';
    case 'origin_denied':
      return 'Откройте приложение по его основному адресу.';
    case 'key_conflict':
      return 'Не удалось повторить проверку. Начните заново.';
    case 'dependency_unavailable':
    case 'service_unavailable':
      return 'Сервис временно недоступен. Попробуйте чуть позже.';
    default:
      return 'Не удалось получить ответ. Попробуйте ещё раз.';
  }
}

export function newAttempt(code: Problem) {
  return [
    'processing_failed',
    'provider_unavailable',
    'capacity_full',
    'analysis_invalid',
    'changed',
    'invalid_profile',
    'common_unavailable',
    'result_not_found',
    'session_required',
    'login_required',
    'key_conflict',
  ].includes(code);
}
