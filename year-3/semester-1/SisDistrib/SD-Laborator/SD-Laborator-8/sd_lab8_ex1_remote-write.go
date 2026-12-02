package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

/*
1. Implementați în Go protocolul Remote-write (varianta blocantă) pentru un sistem distribuit
format din n noduri (indexate 0, 1, . . . , n−1) care comunică prin canale (chan Message). Fiecare
nod menține o replică locală a unei variabile întregi x (inițializată cu 0). Nodul 0 are rolul fix
de nod principal responsabil pentru obiectul x, iar nodurile 1, . . . , n − 1 sunt replici de backup.
6p

Sistemul procesează secvențial o listă de m operații venite de la clienți, conform pașilor protoco-
lului:
	• La o cerere de citire R id, nodul id returnează imediat valoarea din copia sa locală (R1 , R2 ).

	• La o cerere de scriere W id val, clientul trimite cererea către nodul id (W1 ). Dacă id nu
	este nodul principal, acesta redirecționează cererea către nodul 0 (W2 ). Nodul principal își
	actualizează copia locală, trimite mesaje de actualizare către toate replicile de backup (W3 ),
	așteaptă confirmările ACK de la toate acestea (W4 ) și abia apoi confirmă finalizarea scrierii
	către nodul care a inițializat scrierea (W5 ), permițând procesarea următoarei operații.

Formatul inputului:
• linia 1: n (numărul de noduri) și m (numărul de operații);
• următoarele m linii: câte o operație de forma R id sau W id val (unde 0 ≤ id < n, iar
val ∈ Z).

Formatul outputului: pentru fiecare operație de tip R, se afișează pe câte o linie valoarea citită
din replica locală a nodului respectiv.


*/

func citire() (n int, m int, ops []Operation) {

	file, err := os.Open("input1.txt")
	if err != nil {
		fmt.Println("Eroare la deschiderea fisierului")
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	str := scanner.Text()
	cuv := strings.Split(str, " ")

	n, err = strconv.Atoi(cuv[0])
	if err != nil {
		fmt.Println("Eroare la conversia lui n")
	}
	m, err = strconv.Atoi(cuv[1])
	if err != nil {
		fmt.Println("Eroare la conversie lui m")
	}

	ops = make([]Operation, m)
	for i := range m {

		var op Operation

		scanner.Scan()
		str = scanner.Text()
		cuv = strings.Split(str, " ")

		tip := cuv[0]
		if tip != "R" && tip != "W" {
			fmt.Println("Operatie invalida")
		}
		op.tip = tip

		id, err := strconv.Atoi(cuv[1])
		if err != nil {
			fmt.Println("Eroare la conversia id-ului")
		}
		if id < 0 || id >= n {
			fmt.Println("Id inexistent")
		}
		op.serverId = id

		if len(cuv) == 3 {

			if tip == "R" {
				fmt.Println("Numar invalid de operanzi ")
			} else {

				value, err := strconv.Atoi(cuv[2])
				if err != nil {
					fmt.Println("Eroare la conversie")
				}
				op.value = value
			}
		}
		ops[i] = op

	}

	if scanner.Err() != nil {
		fmt.Println("yey am scapat de warning")
	}

	return n, m, ops
}

type Message struct {
	senderId int
	value    int
	info     string
}

type Operation struct {
	tip      string
	serverId int
	value    int
}

type Node struct {
	id    int
	x     int //memoria nodului
	inbox chan Message
}

// functie care returneaza un mesaj cu memoria locala a unui nod
func (node *Node) read() Message {
	return Message{senderId: node.id, value: node.x, info: "R2"}
}

// functie care da write pe memoria unui nod
func (node *Node) write(value int) {
	node.x = value
}

// functie care proceseaza requesturi de tip read sau write si mesaje intre noduri
func (node *Node) run(clientChan chan Message, nodes []Node, leaderId int) {

	//numarul de ACKs primit de catre lider
	var acks int = 0

	//parcurgem mesajele
	for msg := range node.inbox {
		if msg.info == "R1" { //cerere de read primita de la client
			var readResponse Message = node.read()
			clientChan <- readResponse //R2

		} else { //cerere de write

			if node.id == leaderId {
				//NODUL PRINCIPAL

				switch msg.info {

				//primim write request de la client sau de la alt nod
				case "W1", "W2":
					//serverul isi actualizeaz mai intai valoarea proprie
					node.write(msg.value)

					//request catre celalte noduri sa isi actualizeze memoria locala
					var updateRequest Message = Message{senderId: msg.senderId, value: node.x, info: "W3"}
					if updateRequest.senderId == -1 { //write request de la client primit direct catre serverul principal
						updateRequest.senderId = node.id
					}

					//cere nodurilor de backup sa dea update
					for i := range len(nodes) {
						if i != leaderId {
							nodes[i].inbox <- updateRequest
						}
					}

				//serverul primeste confirmare ca valoarea s-a updatat
				case "W4":

					//varianta BLOCANTA!! trimitem doar cand am primit ACK de la toti
					acks += 1

					if acks == len(nodes)-1 { //am primit confirmarea de update de la toate nodurile backup

						acks = 0

						//ackoldegment ca write-ul s-a terminat
						var writeACK Message = Message{senderId: msg.senderId, value: node.x, info: "W5"}

						if msg.senderId == leaderId { //trimitem direct catre client
							clientChan <- writeACK
						} else { //trimitem catre nodul care a initiat requestul care trimite mai departe catre client
							nodes[msg.senderId].inbox <- writeACK
						}
					}

				}

			} else {
				//NOD DE BACKUP

				switch msg.info {

				//cerere de write primita de la client
				case "W1":
					//redirectionam cererea catre nodul principal
					forwardRequest := Message{senderId: node.id, value: msg.value, info: "W2"}
					nodes[leaderId].inbox <- forwardRequest

				//update request de la nodul principal
				case "W3":
					//updatam copia locala
					node.write(msg.value)

					//trimitem ACK ca s-a updatat valoarea
					var updateACK Message = Message{senderId: msg.senderId, value: node.x, info: "W4"}
					nodes[leaderId].inbox <- updateACK

				//ackoledge ca write-ul s a terminat
				case "W5":
					//ii trimitem clientului
					var writeACK Message = Message{senderId: node.id, value: node.x, info: "W5"}
					clientChan <- writeACK

				}

			}

		}
	}
}

func RemoteWrite(n int, m int, ops []Operation) {

	//cream nodurile
	var nodes []Node = make([]Node, n)
	leaderId := 0 //nodul principal
	for i := range n {
		nodes[i] = Node{id: i, x: 0, inbox: make(chan Message)}
	}

	//canal comunicant intre client si noduri
	var clientChan chan Message = make(chan Message)

	//pornim nodurile
	for i := range n {
		go nodes[i].run(clientChan, nodes, leaderId)
	} //acum ele ruleaza in paralel si asteapta requesturi de read sau write de la client

	//parcurgem operatiile
	for _, op := range ops {
		switch op.tip {
		case "R":
			readRequest := Message{senderId: -1, value: -1, info: "R1"}
			nodes[op.serverId].inbox <- readRequest

			response := <-clientChan
			//fmt.Println(response)

			fmt.Println(response.value)

		case "W":
			writeRequest := Message{senderId: -1, value: op.value, info: "W1"}
			nodes[op.serverId].inbox <- writeRequest

			// response := <-clientChan
			// fmt.Println(response)

			//asteptam confirmarea
			<-clientChan
		}
	}

	//inchidem nodurile
	for i := range nodes {
		close(nodes[i].inbox)
	}

}

func main() {

	n, m, ops := citire()
	//fmt.Println(n, m, ops)
	RemoteWrite(n, m, ops)
}
