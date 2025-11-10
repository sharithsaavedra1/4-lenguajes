// Ejemplo 1
class Cuenta {
  #saldo = 1000;
  mostrarSaldo() {
    console.log(this.#saldo);
  }
}

// Ejemplo 2
class Usuario {
  #clave = "1234";
  cambiarClave(nuevaClave) {
    this.#clave = nuevaClave;
  }
}

// Ejemplo 3
class Banco {
  #nombre = "Banco Central";
  mostrarNombre() {
    console.log(this.#nombre);
  }
}

// Ejemplo 4
class Auto {
  #velocidad = 0;
  acelerar() {
    this.#velocidad += 10;
  }
}

// Ejemplo 5
class Persona {
  #edad = 21;
  mostrarEdad() {
    console.log(this.#edad);
  }
}
