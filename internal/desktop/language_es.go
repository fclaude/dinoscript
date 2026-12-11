package desktop

var spanishUI = map[string]string{
	"Language":                             "Idioma",
	"System language":                      "Idioma del sistema",
	"Examples":                             "Ejemplos",
	"Hello, dinosaur!":                     "¡Hola, dinosaurio!",
	"Make a decision":                      "Toma una decisión",
	"Count with a loop":                    "Cuenta con un ciclo",
	"Fibonacci numbers":                    "Números de Fibonacci",
	"Is it prime?":                         "¿Es primo?",
	"Pip Reads Your Mind":                  "Pip te lee la mente",
	"Rock, Paper, Scissors":                "Cachipún",
	"Learn":                                "Aprender",
	"Smaller text":                         "Reducir el tamaño del texto",
	"Larger text":                          "Aumentar el tamaño del texto",
	"Go to error":                          "Ir al error",
	"Ln %d, Col %d":                        "Lín. %d, col. %d",
	"My files":                             "Mis archivos",
	"New":                                  "Nuevo",
	"Open":                                 "Abrir",
	"Save":                                 "Guardar",
	"%s (edited)":                          "%s (con cambios)",
	"Untitled.ds":                          "Sin título.ds",
	"Untitled %d.ds":                       "Sin título %d.ds",
	"Close file":                           "Cerrar archivo",
	"Run  F5":                              "Ejecutar  F5",
	"Stop":                                 "Detener",
	"Code":                                 "Código",
	"Output":                               "Salida",
	"Clear":                                "Limpiar",
	"Ready.":                               "Todo listo.",
	"Run your code to see what it prints.": "Ejecuta tu código para ver el resultado.",
	"Program input":                        "Entrada del programa",
	"That input is too long.":              "La entrada es demasiado larga.",
	"This program is too large. Try a smaller file.": "Este programa es demasiado grande. Prueba con un archivo más pequeño.",
	"Typing": "Escritura",
	"Couldn't recover this draft automatically. Use Save to keep your work.": "No se pudo recuperar este borrador automáticamente. Usa Guardar para conservar tu trabajo.",
	"Running…":                 "Ejecutando…",
	"Press Enter to continue.": "Presiona Enter para continuar.",
	"Enter a whole number in Output and press Enter.": "Ingresa un número entero en Salida y presiona Enter.",
	"Stopping…":                              "Deteniendo…",
	"Finished.":                              "Ejecución terminada.",
	"Stopped.":                               "Ejecución detenida.",
	"Fix the error in Output and run again.": "Corrige el error que aparece en Salida y vuelve a ejecutar el programa.",
	"Leave this program?":                    "¿Salir de este programa?",
	"Save it first if you want to keep your changes.": "Guárdalo primero si quieres conservar los cambios.",
	"Discard changes":      "Descartar cambios",
	"Cancel":               "Cancelar",
	"Couldn't open %s: %v": "No se pudo abrir %s: %v",
	"Couldn't open %s.":    "No se pudo abrir %s.",
	"Opened %s.":           "Se abrió %s.",
	"Opened %s":            "Se abrió %s",
	"The saved file has changed. Choose where to save a copy.":   "El archivo guardado cambió. Elige dónde guardar una copia.",
	"That file is open in another tab. Choose a different name.": "Ese archivo está abierto en otra pestaña. Elige otro nombre.",
	"Couldn't save %s: %v":                                    "No se pudo guardar %s: %v",
	"Couldn't save %s.":                                       "No se pudo guardar %s.",
	"Saved %s.":                                               "Se guardó %s.",
	"this program is too large to open":                       "el programa es demasiado grande para abrirlo",
	"save the program as UTF-8 text and try again":            "guarda el programa como texto UTF-8 y vuelve a intentarlo",
	"this file contains characters the editor cannot display": "el archivo contiene caracteres que el editor no puede mostrar",
	"Couldn't save the language preference.":                  "No se pudo guardar la preferencia de idioma.",
	"Couldn't open the Dinoscript book.":                      "No se pudo abrir el cuaderno de Dinoscript.",
	"Choose a lesson":                                         "Elige una lección",
	"Cover":                                                   "Portada",
	"Previous":                                                "Anterior",
	"Next":                                                    "Siguiente",
	"Try code":                                                "Probar código",
	"Save PDF…":                                               "Guardar PDF…",
	"By %s":                                                   "Por %s",
	"Choose **Next** to begin, or pick a lesson from the list.": "Elige **Siguiente** para empezar o selecciona una lección de la lista.",
	"Try it":                       "Ponlo a prueba",
	"Pip's hint":                   "Pista de Pip",
	"Lesson %d of %d":              "Lección %d de %d",
	"Lesson %02d.ds":               "Lección %02d.ds",
	"Press F5 to run your lesson.": "Presiona F5 para ejecutar el código de la lección.",
	"Couldn't save the PDF.":       "No se pudo guardar el PDF.",
	"Reset":                        "Restaurar",
	"Reset %s.":                    "Se restauró %s.",
	"Type your answer and press Enter.":        "Escribe tu respuesta y presiona Enter.",
	"Please enter a whole number, such as 7.":  "Ingresa un número entero, como 7.",
	"Show Pip's hint":                          "Ver pista de Pip",
	"Hide Pip's hint":                          "Ocultar pista de Pip",
	"Cheat sheet":                              "Guía rápida",
	"cheat_sheet_markdown": `# Guía rápida de Pip

> ¡Ten esto a mano cuando inventes tus propios juegos y acertijos!

### Mostrar texto y hacer preguntas
` + "```text\n" + `print("¡Hola, ", nombre, "!")
let n = readint()       # pide un número entero
let texto = readtext()  # pide un texto
pause()                 # espera a que presiones Enter
let dado = random(1, 6) # elige un número entero del 1 al 6
` + "```" + `

### Guardar valores con let
` + "```text\n" + `let puntos = 0
let puntos = puntos + 1
` + "```" + `

### Tomar decisiones con if
` + "```text\n" + `if puntos >= 10 then
  print("¡Ganaste!")
else if puntos >= 5 then
  print("¡Casi!")
else
  print("¡Inténtalo de nuevo!")
end if
` + "```" + `

### Repetir con while y for
` + "```text\n" + `let cuenta = 1
while cuenta <= 5 do
  print(cuenta)
  let cuenta = cuenta + 1
end while

for n in [2, 4, 6] do
  print(n)
end for
` + "```" + `

### Crear tu propia función
` + "```text\n" + `function doble(x)
  output x * 2
end function
` + "```" + `

### Operadores útiles
` + "`+` `-` `*` `/` (decimal) · `//` (división entera) · `%` (resto) · `=` `!=` `<` `<=` `>` `>=` · `and` `or` `not`",
}
