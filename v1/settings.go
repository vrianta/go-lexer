package golexer

type Delimiter struct {
	Start []byte
	End   []byte
}

type Settings struct {
	/*
	 * Mention Indentations where you want to capture perticular pattern in the text
	 * Example you want to have everything inside "" so youe Indentation will be START: " END: "
	 */
	Indentations []Delimiter
	/*
	 * Operator are the Operators which you would like to identify while persing
	 * can be anything starting from = to *
	 */
	Operators [][]byte

	/*
	 * Accessors are those items which we use to access child items
	 * Some cases this might be needed
	 */
	Accessors [][]byte

	/*
	 * End of line which indicates when to start looking for new code
	 * for exaple go use \n c uses ;
	 */
	LineEnd []byte // tell what is considered as end of line can be ; : \n etc

	// switches
	RegisterSpaces bool
	RegisterTabs   bool
}
