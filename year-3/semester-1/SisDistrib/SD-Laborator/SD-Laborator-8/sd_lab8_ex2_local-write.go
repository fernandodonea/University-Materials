package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

/*
Implementați în Go protocolul Local-write pentru un sistem distribuit cu n noduri (0, 1, . . . , n−1)
care partajează variabila întreagă x (inițializată cu 0). Inițial, nodul 0 deține statutul de replică
principală pentru x, iar toate celelalte noduri cunosc identitatea nodului principal curent. 6p
Sistemul va suporta trei tipuri de comenzi:
	• R id: nodul id citește și afișează valoarea curentă din copia sa locală (R1 , R2).
	• W id val: clientul solicită scrierea valorii val pe nodul id (W1 ). Dacă id nu este replica
	principală curentă, acesta solicită vechiului nod principal transferul obiectului x și al dreptu-
	lui de coordonare (W2 ), devenind noua replică principală (și actualizând această informație
	în sistem). Ulterior, noul nod principal execută scrierea local și confirmă imediat finalizarea
	către client (W3 ), fără a actualiza încă replicile de backup.
	• SYNC: simulează reconectarea / sincronizarea periodică; nodul care deține în acel moment
	rolul de replică principală propagă valoarea sa curentă către toate replicile de backup (W4)
	și așteaptă confirmările ACK (W5).


Formatul inputului:
• linia 1: n (numărul de noduri) și m (numărul de comenzi);
• următoarele m linii: comenzi de forma R id, W id val sau SYNC.
Formatul outputului: pentru fiecare comandă R id, se afișează pe o linie nouă valoarea citită
local de nodul id (evidențiind astfel citirile temporar expirate înainte de SYNC și convergența
replicilor după SYNC).
*/

func citire() (n int, m int, ops []Operation) {

	file, err := os.Open("input2.txt")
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

		if len(cuv) >= 1 {
			tip := cuv[0]
			if tip != "R" && tip != "W" && tip != "SYNC" {
				fmt.Println("Operatie invalida")
			}
			op.tip = tip
		}

		if len(cuv) >= 2 {
			id, err := strconv.Atoi(cuv[1])
			if err != nil {
				fmt.Println("Eroare la conversia id-ului")
			}
			if id < 0 || id >= n {
				fmt.Println("Id inexistent")
			}
			op.serverId = id

		}

		if len(cuv) == 3 {

			if cuv[0] != "W" {
				fmt.Println("Numar invalid de operanzi ")
			} else {

				value, err := strconv.Atoi(cuv[2])
				if err != nil {
					fmt.Println("Eroare la conversie")
				}
				op.value = value
			}
		}
		if len(cuv) > 3 {
			continue
		} else {
			ops[i] = op
		}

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
	id       int
	x        int //memoria nodului
	pending  int //valoarea pe care clientul vrea sa o scrie
	inbox    chan Message
	leaderId int //nodul principal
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
func (node *Node) run(clientChan chan Message, nodes []Node) {

	var acks int = 0

	for msg := range node.inbox {
		if msg.info == "R1" { //cerere de read primita de la un client
			clientChan <- node.read()

		} else { //cerere de write sau sync primita de la un client

			if node.id == node.leaderId {
				//nod PRINCIPAL
				switch msg.info {
				case "W1": //cerere de write
					if msg.senderId == -1 { //mesaj venit de la client
						node.write(msg.value)
					} else { //s-a tranferat leadershipu

						//prelucram vechiul obiect
						node.write(msg.value)

						node.write(node.pending) //scriem valoarea ceruta de client
					}

					var writeACK Message = Message{senderId: node.id, value: node.x, info: "W3"}
					clientChan <- writeACK

				case "W2": //liderul primeste un request ca alt nod sa devina noul lider
					node.leaderId = msg.senderId

					//transmitem in sistem ca avem un nou lider
					var updateLeader Message = Message{senderId: msg.senderId, value: msg.value, info: "W2"}
					for i := range nodes {
						if i != node.id {
							nodes[i].inbox <- updateLeader
						}
					}

					newLiderId := node.leaderId
					//liderul vechi transfera obiectul x si dreptul de coordonare
					nodes[newLiderId].inbox <- Message{senderId: node.id, value: node.x, info: "W1"}

				case "W5":
					acks += 1
					if acks == len(nodes)-1 { //am primit ack de la toate nodurile ca s a dat update
						acks = 0
						var syncACK Message = Message{senderId: node.id, value: node.x, info: "W5"}
						clientChan <- syncACK
					}

				case "SYNC":

					//transmitem backupurilor sa isi updateze valoarea
					var updateRequest Message = Message{senderId: node.id, value: node.x, info: "W4"}

					for i := range nodes {
						if i != node.id {
							nodes[i].inbox <- updateRequest
						}
					}

				}

			} else {
				//nod SECUNDAR
				switch msg.info {
				case "W1": //clientul cere sa scrie pe un nod secundar

					node.pending = msg.value

					//nodul solicita liderului ca el sa devina nod principal
					var leaderRequest Message = Message{senderId: node.id, value: msg.value, info: "W2"}
					currentLeaderId := node.leaderId
					nodes[currentLeaderId].inbox <- leaderRequest

				case "W2": //cerere de leaderUpdate primita de la vechiul lider
					//updatam noul lider
					node.leaderId = msg.senderId

				case "W4":
					newValue := msg.value
					node.write(newValue)

					//trimitem acknoledgement liderului ca am facut update
					var updateACK Message = Message{senderId: node.id, value: node.x, info: "W5"}
					nodes[msg.senderId].inbox <- updateACK

				}

			}

		}

	}

}

func LocalWrite(n int, m int, ops []Operation) {

	var currentLeaderId int = 0

	//cream nodurile
	var nodes []Node = make([]Node, n)
	for i := range n {
		nodes[i] = Node{id: i, x: 0, inbox: make(chan Message), leaderId: currentLeaderId}
	}

	var clientChan chan Message = make(chan Message)

	//pornim nodurile
	for i := range n {
		go nodes[i].run(clientChan, nodes)
	}

	//parcurgem operatiile
	for _, op := range ops {
		switch op.tip {
		case "R":
			var readRequest Message = Message{senderId: -1, value: -1, info: "R1"}
			nodes[op.serverId].inbox <- readRequest

			readResponse := <-clientChan
			fmt.Println(readResponse.value)
		case "W":
			var writeRequest Message = Message{senderId: -1, value: op.value, info: "W1"}
			nodes[op.serverId].inbox <- writeRequest

			writeResponse := <-clientChan
			currentLeaderId = writeResponse.senderId

		case "SYNC":
			var syncRequest Message = Message{senderId: -1, value: -1, info: "SYNC"}
			nodes[currentLeaderId].inbox <- syncRequest

			<-clientChan

		}
	}

	//inchidem serverele
	for i := range n {
		close(nodes[i].inbox)
	}

}

func main() {

	n, m, ops := citire()
	//fmt.Println(n, m, ops)
	LocalWrite(n, m, ops)

}
