package grabs

type decisionIn struct{ run int }

func runInput(run int) decisionIn { return decisionIn{run: run} }

func rssInput(run int) decisionIn { return decisionIn{run: run} }

func refused() decisionIn { return decisionIn{} }

func pressed(run int) decisionIn { return decisionIn{run: run} }
