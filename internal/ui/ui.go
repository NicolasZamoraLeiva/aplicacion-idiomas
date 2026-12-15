// Package ui is the catalog for the application chrome.
// Study-language text never comes from here.
package ui

import "strings"

const (
	Spanish = "es"
	English = "en"
	Russian = "ru"
)

// Supported reports whether lang is an exact interface-language code.
func Supported(lang string) bool {
	switch lang {
	case Spanish, English, Russian:
		return true
	default:
		return false
	}
}

// Normalize maps a stored interface language to Spanish, English, or Russian.
// Anything else falls back to Spanish, the original language of the app.
func Normalize(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case English, "en-us", "en-gb":
		return English
	case Russian, "ru-ru":
		return Russian
	default:
		return Spanish
	}
}

func T(lang, key string) string {
	lang = Normalize(lang)
	if v, ok := text[lang][key]; ok && v != "" {
		return v
	}
	if lang != Spanish {
		if v, ok := text[Spanish][key]; ok {
			return v
		}
	}
	return "??" + key
}

var text = map[string]map[string]string{
	Spanish: {
		"app.name":           "Idiomas",
		"app.eyebrow":        "Práctica de idiomas",
		"nav.activities":     "Actividades",
		"nav.settings":       "Ajustes",
		"activity.translate": "Traducción",

		"lang.eng": "Inglés",
		"lang.rus": "Ruso",

		"ui_lang.es": "Español",
		"ui_lang.en": "English",
		"ui_lang.ru": "Русский",

		"prompt.to_eng":   "Traduce al inglés",
		"prompt.to_rus":   "Traduce al ruso",
		"prompt.choose":   "Elige una traducción",
		"prompt.type":     "Escribe la traducción",
		"prompt.submit":   "Corregir",
		"prompt.instant":  "Práctica instantánea",
		"prompt.question": "Pregunta %d de %d",

		"result.exact":    "Correcto",
		"result.partial":  "Casi",
		"result.wrong":    "Incorrecto",
		"result.given":    "Tu respuesta:",
		"result.accepted": "Se aceptaba:",
		"result.points":   "Puntos de esta pregunta:",
		"result.running":  "Respondidas %d de %d · Puntaje %s",

		"summary.title":       "Resultado",
		"summary.details":     "Ver el detalle",
		"summary.again":       "Otra partida",
		"summary.back":        "Volver a practicar",
		"summary.empty":       "Esta partida no tiene respuestas.",
		"summary.instant":     "Práctica instantánea, sin puntaje final.",
		"summary.row_prompt":  "Palabra",
		"summary.row_given":   "Respuesta",
		"summary.row_outcome": "Resultado",
		"summary.row_points":  "Puntos",

		"settings.title": "Ajustes",
		"settings.intro": "Estos ajustes cambian la dificultad, la complejidad y la extensión de Traducción. La siguiente palabra ya los usa.",
		"settings.save":  "Guardar",
		"settings.saved": "Ajustes guardados.",
		"settings.about": "Acerca de",

		"about.tatoeba": "Oraciones de Tatoeba, con licencia CC BY 2.0 FR. Parte del corpus también está en CC0.",

		"empty.title":        "Todavía no hay palabras importadas",
		"empty.body":         "Importa oraciones cortas de Tatoeba en inglés y ruso. El archivo de muestra del repositorio sirve para probar:",
		"empty.command_note": "Para el corpus completo, usa los exportes por idioma de Tatoeba y links.csv con las mismas opciones.",

		"error.same_language": "El idioma origen y el idioma objetivo tienen que ser distintos.",
		"error.invalid":       "Revisa los ajustes: hay un valor que no sirve.",
		"error.not_found":     "No hay una partida con ese número.",
		"error.no_items":      "No hay palabras con estos ajustes. Prueba otra banda de dificultad.",
		"error.generic":       "No se pudo completar la acción.",

		"setting.category.languages": "Configuración de idioma",
		"setting.ui_lang":            "Idioma de la interfaz",
		"setting.ui_lang.help":       "Títulos, descripciones y el resto de la aplicación se muestran en este idioma.",

		"setting.user_lang":           "Idioma origen",
		"setting.user_lang.help":      "El idioma que ya conoces, dentro del par de estudio.",
		"setting.target_lang":         "Idioma objetivo",
		"setting.target_lang.help":    "El idioma que estás practicando.",
		"setting.direction":           "Dirección",
		"setting.direction.help":      "Desde tu idioma hacia el objetivo, al revés, o mezclado.",
		"setting.direction.to_target": "Hacia el idioma objetivo",
		"setting.direction.to_user":   "Hacia mi idioma",
		"setting.direction.mixed":     "Mezclado",
		"setting.mode":                "Modo",
		"setting.mode.help":           "Una partida tiene un puntaje final. La práctica instantánea entrega palabras sueltas.",
		"setting.mode.instant":        "Práctica instantánea",
		"setting.mode.quiz":           "Partida",
		"setting.quiz_size":           "Preguntas de la partida",
		"setting.quiz_size.help":      "Cuántas palabras tiene la siguiente partida.",
		"setting.input":               "Cómo responder",
		"setting.input.choice":        "Elegir de un listado",
		"setting.input.type":          "Escribir",
		"setting.option_count":        "Opciones del listado",
		"setting.option_count.help":   "Incluye la respuesta correcta.",
		"setting.tolerance":           "Tolerancia al escribir",
		"setting.tolerance.help":      "Ediciones permitidas. El acierto exacto vale 1 y uno dentro de la tolerancia vale 0,5.",
		"setting.difficulty":          "Dificultad",
		"setting.difficulty.help":     "Según la frecuencia en el corpus importado. 1 es lo más frecuente.",
		"setting.difficulty.any":      "Cualquiera",
		"setting.difficulty.1":        "1 · muy frecuentes",
		"setting.difficulty.2":        "2",
		"setting.difficulty.3":        "3",
		"setting.difficulty.4":        "4",
		"setting.difficulty.5":        "5 · poco frecuentes",
		"setting.distractors":         "Opciones incorrectas",
		"setting.distractors.help":    "El largo parecido usa palabras de una longitud similar a la correcta.",
		"setting.distractors.random":  "Al azar",
		"setting.distractors.length":  "Largo parecido",
		"setting.max_tokens":          "Largo del texto",
		"setting.max_tokens.help":     "En esta versión el máximo es una palabra. El filtro queda listo para frases.",

		"message.no_items_title": "Sin palabras para estos ajustes",
		"message.settings_link":  "Cambiar ajustes",
	},
	English: {
		"app.name":           "Languages",
		"app.eyebrow":        "Language practice",
		"nav.activities":     "Activities",
		"nav.settings":       "Settings",
		"activity.translate": "Translation",

		"lang.eng": "English",
		"lang.rus": "Russian",

		"ui_lang.es": "Español",
		"ui_lang.en": "English",
		"ui_lang.ru": "Русский",

		"prompt.to_eng":   "Translate into English",
		"prompt.to_rus":   "Translate into Russian",
		"prompt.choose":   "Choose a translation",
		"prompt.type":     "Type the translation",
		"prompt.submit":   "Check",
		"prompt.instant":  "Instant practice",
		"prompt.question": "Question %d of %d",

		"result.exact":    "Correct",
		"result.partial":  "Close",
		"result.wrong":    "Incorrect",
		"result.given":    "Your answer:",
		"result.accepted": "Accepted:",
		"result.points":   "Points for this question:",
		"result.running":  "Answered %d of %d · Score %s",

		"summary.title":       "Result",
		"summary.details":     "See the details",
		"summary.again":       "Another round",
		"summary.back":        "Back to practice",
		"summary.empty":       "This round has no answers.",
		"summary.instant":     "Instant practice, with no final score.",
		"summary.row_prompt":  "Word",
		"summary.row_given":   "Answer",
		"summary.row_outcome": "Result",
		"summary.row_points":  "Points",

		"settings.title": "Settings",
		"settings.intro": "These settings change the difficulty, complexity, and length of Translation. The next word already uses them.",
		"settings.save":  "Save",
		"settings.saved": "Settings saved.",
		"settings.about": "About",

		"about.tatoeba": "Sentences from Tatoeba, licensed CC BY 2.0 FR. Part of the corpus is also CC0.",

		"empty.title":        "No words imported yet",
		"empty.body":         "Import short Tatoeba sentences in English and Russian. The sample file in the repository is enough to try it:",
		"empty.command_note": "For the full corpus, use Tatoeba's per-language exports and links.csv with the same options.",

		"error.same_language": "The source language and the target language have to be different.",
		"error.invalid":       "Check the settings: one of the values is not valid.",
		"error.not_found":     "There is no round with that number.",
		"error.no_items":      "There are no words for these settings. Try another difficulty band.",
		"error.generic":       "The action could not be completed.",

		"setting.category.languages": "Language settings",
		"setting.ui_lang":            "Interface language",
		"setting.ui_lang.help":       "Titles, descriptions, and the rest of the app are shown in this language.",

		"setting.user_lang":           "Source language",
		"setting.user_lang.help":      "The language you already know, within the study pair.",
		"setting.target_lang":         "Target language",
		"setting.target_lang.help":    "The language you are practicing.",
		"setting.direction":           "Direction",
		"setting.direction.help":      "From your language toward the target, the other way, or mixed.",
		"setting.direction.to_target": "Toward the target language",
		"setting.direction.to_user":   "Toward my language",
		"setting.direction.mixed":     "Mixed",
		"setting.mode":                "Mode",
		"setting.mode.help":           "A round has a final score. Instant practice gives you one word at a time.",
		"setting.mode.instant":        "Instant practice",
		"setting.mode.quiz":           "Round",
		"setting.quiz_size":           "Questions in the round",
		"setting.quiz_size.help":      "How many words the next round has.",
		"setting.input":               "How to answer",
		"setting.input.choice":        "Choose from a list",
		"setting.input.type":          "Type",
		"setting.option_count":        "List options",
		"setting.option_count.help":   "Includes the correct answer.",
		"setting.tolerance":           "Typing tolerance",
		"setting.tolerance.help":      "Allowed edits. An exact match is worth 1 and one within the tolerance is worth 0.5.",
		"setting.difficulty":          "Difficulty",
		"setting.difficulty.help":     "Based on frequency in the imported corpus. 1 is the most frequent.",
		"setting.difficulty.any":      "Any",
		"setting.difficulty.1":        "1 · very frequent",
		"setting.difficulty.2":        "2",
		"setting.difficulty.3":        "3",
		"setting.difficulty.4":        "4",
		"setting.difficulty.5":        "5 · uncommon",
		"setting.distractors":         "Incorrect options",
		"setting.distractors.help":    "Similar length uses words of a length close to the correct one.",
		"setting.distractors.random":  "Random",
		"setting.distractors.length":  "Similar length",
		"setting.max_tokens":          "Text length",
		"setting.max_tokens.help":     "In this version the maximum is one word. The filter is ready for phrases.",

		"message.no_items_title": "No words for these settings",
		"message.settings_link":  "Change settings",
	},
	Russian: {
		"app.name":           "Языки",
		"app.eyebrow":        "Практика языков",
		"nav.activities":     "Задания",
		"nav.settings":       "Настройки",
		"activity.translate": "Перевод",

		"lang.eng": "Английский",
		"lang.rus": "Русский",

		"ui_lang.es": "Español",
		"ui_lang.en": "English",
		"ui_lang.ru": "Русский",

		"prompt.to_eng":   "Переведите на английский",
		"prompt.to_rus":   "Переведите на русский",
		"prompt.choose":   "Выберите перевод",
		"prompt.type":     "Введите перевод",
		"prompt.submit":   "Проверить",
		"prompt.instant":  "Мгновенная практика",
		"prompt.question": "Вопрос %d из %d",

		"result.exact":    "Верно",
		"result.partial":  "Почти",
		"result.wrong":    "Неверно",
		"result.given":    "Ваш ответ:",
		"result.accepted": "Принималось:",
		"result.points":   "Баллы за этот вопрос:",
		"result.running":  "Отвечено %d из %d · Счёт %s",

		"summary.title":       "Результат",
		"summary.details":     "Подробнее",
		"summary.again":       "Ещё раз",
		"summary.back":        "Вернуться к практике",
		"summary.empty":       "В этой партии нет ответов.",
		"summary.instant":     "Мгновенная практика, без итогового счёта.",
		"summary.row_prompt":  "Слово",
		"summary.row_given":   "Ответ",
		"summary.row_outcome": "Результат",
		"summary.row_points":  "Баллы",

		"settings.title": "Настройки",
		"settings.intro": "Эти настройки меняют сложность, состав и длину задания «Перевод». Следующее слово уже их использует.",
		"settings.save":  "Сохранить",
		"settings.saved": "Настройки сохранены.",
		"settings.about": "О программе",

		"about.tatoeba": "Предложения из Tatoeba, лицензия CC BY 2.0 FR. Часть корпуса также доступна под CC0.",

		"empty.title":        "Слова ещё не импортированы",
		"empty.body":         "Импортируйте короткие предложения Tatoeba на английском и русском. Пробного файла из репозитория достаточно, чтобы проверить:",
		"empty.command_note": "Для полного корпуса используйте выгрузки Tatoeba по языкам и links.csv с теми же параметрами.",

		"error.same_language": "Исходный язык и целевой язык должны различаться.",
		"error.invalid":       "Проверьте настройки: одно из значений не подходит.",
		"error.not_found":     "Партии с таким номером нет.",
		"error.no_items":      "Нет слов с этими настройками. Попробуйте другой уровень сложности.",
		"error.generic":       "Не удалось выполнить действие.",

		"setting.category.languages": "Языки",
		"setting.ui_lang":            "Язык интерфейса",
		"setting.ui_lang.help":       "Заголовки, описания и остальной интерфейс показываются на этом языке.",

		"setting.user_lang":           "Исходный язык",
		"setting.user_lang.help":      "Язык, который вы уже знаете, в учебной паре.",
		"setting.target_lang":         "Целевой язык",
		"setting.target_lang.help":    "Язык, который вы практикуете.",
		"setting.direction":           "Направление",
		"setting.direction.help":      "С вашего языка на целевой, наоборот или вперемешку.",
		"setting.direction.to_target": "На целевой язык",
		"setting.direction.to_user":   "На мой язык",
		"setting.direction.mixed":     "Вперемешку",
		"setting.mode":                "Режим",
		"setting.mode.help":           "У партии есть итоговый счёт. Мгновенная практика даёт слова по одному.",
		"setting.mode.instant":        "Мгновенная практика",
		"setting.mode.quiz":           "Партия",
		"setting.quiz_size":           "Вопросы партии",
		"setting.quiz_size.help":      "Сколько слов будет в следующей партии.",
		"setting.input":               "Как отвечать",
		"setting.input.choice":        "Выбрать из списка",
		"setting.input.type":          "Ввести",
		"setting.option_count":        "Варианты в списке",
		"setting.option_count.help":   "Включая правильный ответ.",
		"setting.tolerance":           "Допуск при вводе",
		"setting.tolerance.help":      "Допустимые правки. Точное совпадение даёт 1, а ответ в пределах допуска — 0,5.",
		"setting.difficulty":          "Сложность",
		"setting.difficulty.help":     "По частоте в импортированном корпусе. 1 — самые частые.",
		"setting.difficulty.any":      "Любая",
		"setting.difficulty.1":        "1 · очень частые",
		"setting.difficulty.2":        "2",
		"setting.difficulty.3":        "3",
		"setting.difficulty.4":        "4",
		"setting.difficulty.5":        "5 · редкие",
		"setting.distractors":         "Неверные варианты",
		"setting.distractors.help":    "Похожая длина берёт слова примерно той же длины, что и правильное.",
		"setting.distractors.random":  "Случайно",
		"setting.distractors.length":  "Похожая длина",
		"setting.max_tokens":          "Длина текста",
		"setting.max_tokens.help":     "В этой версии максимум — одно слово. Фильтр уже готов к фразам.",

		"message.no_items_title": "Нет слов для этих настроек",
		"message.settings_link":  "Изменить настройки",
	},
}
