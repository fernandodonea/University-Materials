package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
)

/*

 Simulați în Go modelul epidemic SI (Anti-entropy) în varianta Push pentru o rețea formată
din n noduri (indexate 0, 1, . . . , n−1), reprezentată printr-un graf neorientat cu m muchii. Fiecare
nod rulează ca o gorutină și comunică prin canale (chan Message). La inițializare, doar nodul s
este infectat (state = I), restul fiind susceptibile (state = S).
 5p
Execuția se desfășoară în iterații sincrone. În fiecare iterație t ≥ 1:
• Fiecare nod care era deja în starea I la începutul rundei alege aleator un vecin j și îi trimite
un mesaj de infectare (Push).
• Nodurile care primesc mesajul în runda t devin infectate la finalul rundei și vor putea
propaga informația începând cu runda t + 1.
Formatul inputului:
• linia 1: n (numărul de noduri), m (numărul de muchii) și s (ID-ul nodului infectat inițial);
• următoarele m linii: câte două numere întregi u și v, reprezentând o muchie între nodurile
u și v.
Formatul outputului: numărul de runde necesare pentru ca toate cele n noduri să ajungă în
starea I, urmat pe linia următoare de numărul total de mesaje Push transmise până la finalizarea
acelei runde.


Exemplu de input:
4 4 0
0 1
0 2
1 2
2 3
Exemplu de output:
3
6

*/

func citire(filename string) (n, m, s int, edgs []Edge) {

	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Eroarea la deschiderea fisierului")
		return
	}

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

	s, err = strconv.Atoi(cuv[2])
	if err != nil {
		fmt.Println("Eroare la conversia lui s")
	}

	edgs = make([]Edge, m)
	for i := range m {
		scanner.Scan()
		text = scanner.Text()

		cuv = strings.Split(text, " ")
		var e Edge
		e.u, err = strconv.Atoi(cuv[0])
		if err != nil {
			fmt.Println("Eroarea la conversia nodului u din muchie")
		}
		e.v, err = strconv.Atoi(cuv[1])
		if err != nil {
			fmt.Println("Eroare la conversia nodului v din muchie ")
		}

		edgs[i] = e
	}

	if scanner.Err() != nil {
		fmt.Println("Eroare la scanner")
	}

	return n, m, s, edgs

}

type Set map[int]struct{}

func (s Set) add(id int) {
	s[id] = struct{}{}
}
func (s Set) len() int {
	return len(s)
}

// muchie intre doua noduri, cu id-urile u si v
type Edge struct {
	u int
	v int
}

type Message struct {
	senderId int
	info     string /*
		PUSH=mesaj primit de la vecin
		INFECT=sa trimita un mesaj
		ACK=confirmare ca mesajele anterioare au fost procesate
	*/
	value float32
}

type Node struct {
	id      int     //id-ul nodului
	value   float32 //valoarea nodului
	state   string  //I=infectiv, S=susceptibil
	inbox   chan Message
	ngbhChs []chan Message //lista de pointeri catre inbox-ul vecinilor
}

// functie in care un nod infectat isi trimite valoarea unui vecin aleator
func (node *Node) push() {

	n := len(node.ngbhChs)
	//inbox-ul unui vecin random
	randNbgh := rand.Intn(n)

	var msg Message = Message{senderId: node.id, value: node.value, info: "PUSH"}
	node.ngbhChs[randNbgh] <- msg

}

// functie prin care un nod parcurge inbox-ul sau si proceseaza mesaje
func (node *Node) run(wg *sync.WaitGroup) {

	for msg := range node.inbox {
		switch msg.info {
		case "INFECT": //nodul trimite un mesaj PUSH de infectare
			node.push()
			wg.Done()
		case "PUSH": //nodul primeste un mesaj de la alt nod
			node.value = (node.value + msg.value) / 2
			node.state = "I"
		case "ACK": //ne asiguram ca nodul a procesat mesajele si putem trece la iteratia urmatoare
			wg.Done()
		}

	}

}

// functie care creeaza nodurile, face legatura intrele ele folosind muchiile din graf si returneaza o lista cu nodurile
func makeNodes(n, s int, edgs []Edge) (nodes []Node) {
	//cream nodurile
	nodes = make([]Node, n)
	for i := range n {
		randValue := float32(rand.Intn(n))
		neighbours := make([]chan Message, 0)

		var node Node = Node{id: i, value: randValue, state: "S", inbox: make(chan Message, n), ngbhChs: neighbours}
		nodes[i] = node
	}

	//facem legatura dintre vecini
	for _, e := range edgs {
		nodes[e.u].ngbhChs = append(nodes[e.u].ngbhChs, nodes[e.v].inbox)
		nodes[e.v].ngbhChs = append(nodes[e.v].ngbhChs, nodes[e.u].inbox)

	}
	//infectam nodul cu id-ul S
	nodes[s].state = "I"

	return nodes

}
func AntiEntropy(n, m, s int, edgs []Edge) (t, msgCt int) {

	//numarul de iteratii
	t = 0
	//numarul total de mesaje Push trimise
	msgCt = 0

	var nodes []Node = makeNodes(n, s, edgs)

	//multime cu id-urilor nodurilor infectate (set deci id-urile sunt unice)
	var infectedNodes Set = make(Set)

	var wg sync.WaitGroup

	//pornim nodurile
	for i := range nodes {
		go nodes[i].run(&wg)
	}

	//incepem interatiile sincrone
	for {

		//adaugam noile noduri infectate din runda precedenta
		for i := range nodes {
			if nodes[i].state == "I" {
				infectedNodes.add(i)
			}
		}

		//conditia de oprire
		if infectedNodes.len() == n { //toate nodurile sunt infectate
			break
		}

		t = t + 1

		//nodurile infectate incep sa trimita mesaje
		for i := range infectedNodes {
			wg.Add(1)
			var msg Message = Message{senderId: -1, info: "INFECT"}
			msgCt += 1
			nodes[i].inbox <- msg
		}
		//asteptam ca nodurile infectate sa termine de trimis mesajele
		wg.Wait()

		//nodurile proceseaza mesajele primite
		for i := range nodes {
			wg.Add(1)
			var msg Message = Message{senderId: -1, info: "ACK"}
			nodes[i].inbox <- msg
		}
		//asteptam ca nodurile sa-si proceseze mesajele si dupa trecem la runda urmatoare
		wg.Wait()

	}

	//inchidem canalele nodurilor
	for i := range nodes {
		close(nodes[i].inbox)
		//fmt.Println(nodes[i].id, nodes[i].value)
	}

	return t, msgCt

}

func main() {
	n, m, s, edgs := citire("input1.txt")
	t, msgCt := AntiEntropy(n, m, s, edgs)
	fmt.Println(t)
	fmt.Println(msgCt)
}
