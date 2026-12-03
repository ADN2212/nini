package parser

import "errors"

var UnknowPrymaryTypeErr = errors.New("Tipo primario desconocido")
var InvalidAssingmentTargetErr = errors.New("Intento de asignacion invalida")
var OrphanBlockErr = errors.New("Todo bloque debe ser hijo de una sentencia 'si' o 'mientras' ")
var BlockMustBeOpenedAfterWhileErr = errors.New("Se debe abrir un bloque despues de la sentencia 'mientras' ")
var BlockMustBeOpenedAfterElseErr = errors.New("Se debe abrir un bloque despues de la sentencia 'sino' ")
var BlockMustBeOpenedAfterIfErr = errors.New("Se debe abrir un bloque despues de la sentencia 'si' ")
