package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

/*
1. Implementați în Go algoritmul Operational Transformation descris mai sus pentru un editor
colaborativ format din n clienți (0, 1, . . . , n − 1) și un server central, care comunică prin canale
(chan Message). Documentul este un șir de caractere UTF-8, inițial vid ("").
 8p

Ca input, se citește o listă de m comenzi, executate pe rând. Pozițiile din comenzi sunt întot-
deauna valide pentru replica locală a clientului respectiv.
	• INS id pos char: clientul id inserează caracterul char pe poziția pos din replica sa și
adaugă ins(pos, char, id) în buffer.
	• DEL id pos: clientul id șterge caracterul de pe poziția pos din replica sa și adaugă del(pos, id)
în buffer.
	• READ id: afișează replica clientului id, încadrată între ghilimele duble.
	• SYNC: sincronizează clienții, pe rând, în ordinea 0, 1, . . . , n − 1. Pentru fiecare client id și
fiecare operație din bufferul său, în ordine: clientul trimite operația serverului, serverul o
aplică pe documentul său și o trimite celorlalți clienți, iar aceștia o procesează conform
pasului 3 al algoritmului. La final, bufferul clientului id se golește.


Formatul inputului:
• linia 1: n (numărul de clienți) și m (numărul de comenzi);
• următoarele m linii: comenzi de forma INS id pos char, DEL id pos, READ id sau SYNC.

Formatul outputului: pentru fiecare comandă READ id, se afișează pe o linie nouă șirul din
replica clientului id, între ghilimele duble ("...").


*/

func citire(filename string) (n, m int, cmds []Operation) {

	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Fisierul nu a fost gsait")

	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	text := scanner.Text()

	cuv := strings.Split(text, " ")

	n, err = strconv.Atoi(cuv[0])
	if err != nil {
		fmt.Println("Eroare la conversia lui n")
	}

	m, err = strconv.Atoi(cuv[1])
	if err != nil {
		fmt.Println("Eroare la conversia lui m")
	}

	cmds = make([]Operation, m)
	for i := range m {

		scanner.Scan()
		text = scanner.Text()

		cuv = strings.Split(text, " ")
		tip := cuv[0]
		switch tip {
		case "INS":
			id, err := strconv.Atoi(cuv[1])
			if err != nil {
				fmt.Println("Eroarea la conversia id-ului din insert")
			}
			pos, err := strconv.Atoi(cuv[2])
			if err != nil {
				fmt.Println("Eroarea la conversia pozitiei din insert")
			}
			char := cuv[3]

			//!!!UTF8 deci nu len(char)
			if utf8.RuneCountInString(char) != 1 {
				fmt.Println("Eroare, se insereaza un stirng nu un caracter")
			}

			var ins Operation = Operation{info: tip, id: id, pos: pos, char: char}
			cmds[i] = ins

		case "DEL":
			id, err := strconv.Atoi(cuv[1])
			if err != nil {
				fmt.Println("Eroarea la conversia id-ului din delete")
			}
			pos, err := strconv.Atoi(cuv[2])
			if err != nil {
				fmt.Println("Eroarea la conversia pozitiei din delete")
			}

			var del Operation = Operation{info: tip, id: id, pos: pos}
			cmds[i] = del

		case "READ":
			id, err := strconv.Atoi(cuv[1])
			if err != nil {
				fmt.Println("Eroarea la conversia id-ului din read")
			}

			var read Operation = Operation{info: tip, id: id}
			cmds[i] = read
		case "SYNC":
			var sync Operation = Operation{info: tip}
			cmds[i] = sync

		default:

		}
	}

	if scanner.Err() != nil {
		fmt.Println("Eroare la scanner")
	}

	return n, m, cmds

}

type Operation struct {
	info string //tipul operatie INSERT, DELETE, READ sau SYNC sau NOOP
	id   int    //id-ul clientului care efectueaza comanda
	pos  int    //pozitia la care se efectueaza comanda
	char string //caracterul pe care il inseram
}

// Inclusion Transformation
// transforma operatia O1 in raport cu operatia O2
func IT(O1, O2 Operation) (O Operation) {

	O = O1 //operatia ramane neschimbata daca criteriile nu sunt indeplinite

	if O1.info == "INS" && O2.info == "INS" {
		if O2.pos < O1.pos || (O1.pos == O2.pos && O2.id < O1.id) {
			O = Operation{info: "INS", pos: O1.pos + 1, char: O1.char, id: O1.id}
		}
	} else if O1.info == "INS" && O2.info == "DEL" {
		if O2.pos < O1.pos {
			O = Operation{info: "INS", pos: O1.pos - 1, char: O1.char, id: O1.id}
		}
	} else if O1.info == "DEL" && O2.info == "INS" {
		if O2.pos <= O1.pos {
			O = Operation{info: "DEL", pos: O1.pos + 1, id: O1.id}
		}
	} else if O1.info == "DEL" && O2.info == "DEL" {
		if O2.pos < O1.pos {
			O = Operation{info: "DEL", pos: O1.pos - 1, id: O1.id}
		} else if O2.pos == O1.pos {
			O = Operation{info: "NOOP"}
		}
	}

	return O
}

type Message struct {
	senderId int //-1 pentru server si -2 pentru client
	op       Operation
	info     string
	reply    chan bool //canal in care se confirma catre sender
}

type Node struct {
	id          int         //id-ul clientului
	document    []string    //copia locala a documentului
	buffer      []Operation //operatiile locale pe care serverul nu le a primit
	inbox       chan Message
	serverInbox chan Message
}

// functie care aplica o operatie pe copia locala a documentului
// NU MODIFICA BUFFERUL
func (node *Node) apply(op Operation) {
	switch op.info {
	case "INS":
		node.document = append(node.document, "")              //adaugam un element gol adica facem loc
		copy(node.document[op.pos+1:], node.document[op.pos:]) //mutam la dreapta cu o pozitie elementele de dupa pos
		node.document[op.pos] = op.char

	case "DEL":
		node.document = append(node.document[0:op.pos], node.document[op.pos+1:]...)
	default: //noop
	}
}

// functie care insereaza caracterul `char` pe pozitia `pos` si adauga in buffer
func (node *Node) ins(pos int, char string) {

	var INS Operation = Operation{info: "INS", id: node.id, pos: pos, char: char}
	node.apply(INS)
	node.buffer = append(node.buffer, INS)
}

// functie care sterge elemtentul de pe pozitia `pos` si adauga in buffer
func (node *Node) del(pos int) {

	var DEL Operation = Operation{info: "DEL", id: node.id, pos: pos}
	node.apply(DEL)
	node.buffer = append(node.buffer, DEL)
}

// functia care afiseaza replica clientului
func (node *Node) read() {
	fmt.Print(`"`)
	for i := range len(node.document) {
		fmt.Print(node.document[i])
	}
	fmt.Print(`"`)
	fmt.Println()
}

// functie care aplica o operatie primita de la server si updateaza bufferul
func (node *Node) receive(msg Message) {
	//operatia primita de la server
	var S Operation = msg.op
	var new_buffer []Operation = make([]Operation, 0) // L1 , L2 , ..., Lk , in ordine
	for _, L := range node.buffer {                   // L adaptata la S ( pentru server )
		new_buffer = append(new_buffer, IT(L, S)) // S adaptata la L ( pentru replica locala )
		S = IT(S, L)
	}
	node.buffer = new_buffer
	node.apply(S) // S include acum efectul operatiilor Li
}

// functie care trimite operatiile din bufferul propriu catre server si apoi goleste bufferul
func (node *Node) sync() {
	for _, L := range node.buffer {
		ack := make(chan bool)
		node.serverInbox <- Message{senderId: node.id, op: L, info: "OP", reply: ack}
		<-ack
	}
	//golim bufferul
	node.buffer = make([]Operation, 0)
}

// nodul ruleaza si accepta requesturi
func (node *Node) run() {
	//parcurgem mesajele din inbox
	for msg := range node.inbox {

		switch msg.info {
		case "INS": //clientul aplica operatia de insert pe copia locala si modifica bufferul
			node.ins(msg.op.pos, msg.op.char)

		case "DEL": //clientul sterge operatia
			node.del(msg.op.pos)

		case "READ":
			node.read()

		case "SYNC": //nodul isi sincuieste operatiile cu serverul
			node.sync()
		case "SERVER":
			node.receive(msg)

		default:

		}

		msg.reply <- true

	}
}

func (server *Node) serverRun(nodes []Node) {
	for msg := range server.inbox {

		//aplicam operatia direct pe copia locala a serverului
		server.apply(msg.op)

		//trimitem operatiile si la celelalte noduri
		for i := range nodes {
			if i != msg.senderId {
				ack := make(chan bool)
				var update Message = Message{senderId: server.id, op: msg.op, info: "SERVER", reply: ack}

				nodes[i].inbox <- update
				//asteptam ca nodul sa termine si dupa trimitem la urmatorul nod
				<-ack
			}
		}
		//trimitem inapoi reply nodului ca operatia s a transmis
		msg.reply <- true
	}

}

func OperationalTransformation(n, m int, cmds []Operation) {

	var server = Node{id: -1, document: make([]string, 0), buffer: make([]Operation, 0, m), inbox: make(chan Message, m)}

	var nodes []Node = make([]Node, n)
	for i := range n {
		nodes[i] = Node{
			id:          i,
			document:    make([]string, 0),
			buffer:      make([]Operation, 0),
			inbox:       make(chan Message),
			serverInbox: server.inbox,
		}
	}

	//pornim nodurile
	go server.serverRun(nodes)
	for i := range n {
		go nodes[i].run()
	}

	//parcurgem comenzile
	for i := range cmds {

		var clientChan chan bool = make(chan bool) //confirmare ca putem trece la urmatoarea comanda
		var msg Message = Message{senderId: -2, op: cmds[i], info: cmds[i].info, reply: clientChan}

		if cmds[i].info == "SYNC" {
			for id := range nodes {
				nodes[id].inbox <- msg
				<-clientChan
			}
		} else {
			nodes[cmds[i].id].inbox <- msg
			<-clientChan
		}

	}

	//inchidem canalele nodurilor
	for i := range nodes {
		close(nodes[i].inbox)
	}
	close(server.inbox)

}

func main() {
	n, m, cmds := citire("input1.txt")
	OperationalTransformation(n, m, cmds)
}
