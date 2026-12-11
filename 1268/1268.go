package main

import "sort"

/*
Дан массив строк products и строка searchWord.

Разработайте систему, которая после ввода каждого символа searchWord
предлагает не более трёх названий из products.
Подходят названия, начинающиеся с уже введённой части searchWord.
Если подходящих названий больше трёх, предложите первые три
в лексикографическом порядке.

Верните список списков предложений после ввода каждого символа searchWord.

Пример 1:
Вход:
products := []string{"mobile", "mouse", "moneypot", "monitor", "mousepad"}
searchWord := "mouse"
Выход: [["mobile","moneypot","monitor"],["mobile","moneypot","monitor"],
        ["mouse","mousepad"],["mouse","mousepad"],["mouse","mousepad"]]
Пояснение:
Названия в лексикографическом порядке:
["mobile","moneypot","monitor","mouse","mousepad"].
Для префиксов m и mo подходят все товары, поэтому предлагаются
["mobile","moneypot","monitor"].
Для префиксов mou, mous и mouse система предлагает ["mouse","mousepad"].

Пример 2:
Вход:
products := []string{"havana"}
searchWord := "havana"
Выход: [["havana"],["havana"],["havana"],["havana"],["havana"],["havana"]]
Пояснение:
На каждом шаге ввода система предлагает единственное название "havana".

Ограничения:
1 <= products.length <= 1000
1 <= products[i].length <= 3000
1 <= sum(products[i].length) <= 2 * 10^4
Все строки в products различны.
Строки products[i] состоят из строчных английских букв.
1 <= searchWord.length <= 1000
Строка searchWord состоит из строчных английских букв.
*/

// suggestedProducts возвращает до трёх первых названий для каждого префикса.
// Сортировка собирает совпадения в один диапазон, который затем сужаем.
// Время: O(n L log(n + 1) + m), n = len(products), m = len(searchWord),
// L — максимальная длина названия; сравнение строк занимает до O(L).
// Рабочая память: O(log(n + 1)) для стека сортировки.
// Память результата: O(m) для срезов и строковых заголовков.
// Байты названий не копируются: результат удерживает их исходные буферы.
// Сортировка меняет порядок элементов products на месте.
func suggestedProducts(products []string, searchWord string) [][]string {
	res := [][]string{}
	sort.Strings(products)

	// [l, r] — диапазон совпадений с уже обработанным префиксом.
	// До первого символа префикс пуст, поэтому подходят все названия.
	l, r := 0, len(products)-1
	for i := 0; i < len(searchWord); i++ {
		c := searchWord[i]

		// В прежнем диапазоне нужный символ образует сплошную группу:
		// строки с более коротким префиксом и другими символами — по краям.
		// l <= r защищает индексы среза; проверка длины защищает [i].
		// По условию буквы ASCII, поэтому i — и номер байта, и номер буквы.
		// Каждый сдвиг исключает один товар навсегда: всего O(n) сдвигов.
		for l <= r && (len(products[l]) <= i || products[l][i] != c) {
			l++
		}
		for l <= r && (len(products[r]) <= i || products[r][i] != c) {
			r--
		}

		// Для m и mo подходят все товары из примера 1; при mou остаются
		// только mouse и mousepad. Первые три берём без новой сортировки.
		cur := []string{}
		remain := r - l + 1
		for j := 0; j < min(3, remain); j++ {
			cur = append(cur, products[l+j])
		}

		// Даже когда диапазон исчерпан, каждому символу нужен свой список.
		res = append(res, cur)
	}

	return res
}
