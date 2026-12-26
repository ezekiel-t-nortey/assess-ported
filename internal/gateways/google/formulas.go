package google

func nameFormula() string {
	return `=ARRAYFORMULA(students!A2:B200)`
}

func subTotalFormula() string {
	return `=ARRAYFORMULA(IF(A2:A200<>"", B2:B200+C2:C200+D2:D102+E2:E102,""))`
}

func class50Formula() string {
	return `=ARRAYFORMULA(IF(F2:F102<>"", (F2:F102 / 60)*50, ""))`
}

func exam50Formula() string {
	return `=ARRAYFORMULA(IF(H2:H102<>"", (H2:H102/ 2), ""))`
}

func totalScoreFormula() string {
	return `=ARRAYFORMULA(IF(G2:G102<>"", G2:G102+I2:I102,""))`
}

func gradeFormula() string {
	return `=ARRAYFORMULA(IF(K2:K200<>"", IF(K2:K200>89,1,IF(K2:K200>79,2,IF(K2:K200>69,3,IF(K2:K200>=59,4,IF(K2:K200>54,5,IF(K2:K200>49,6,IF(K2:K200>39,7,IF(K2:K200>35,8,9)))))))), ""))`
}

func positionFormula() string {
	return `=ARRAYFORMULA(
	IF(K2:K200="","",
		LET(
			rank, COUNTIF(K2:K200, ">"&K2:K200) + 1,
			suffix,
				IF(
					(MOD(rank,100)=11)+(MOD(rank,100)=12)+(MOD(rank,100)=13),
					"th",
					CHOOSE(
						MOD(rank,10)+1,
						"th","st","nd","rd","th",
						"th","th","th","th","th"
					)
				),
			rank & suffix
		)
	))`
}

func remarkFormula() string {
	return `=ARRAYFORMULA(IF(K2:K200<>"",IF(K2:K200>79,"Highly proficient",IF(K2:K200>67,"Proficient",IF(K2:K200>53,"Approaching proficiency",IF(K2:K200>39,"Developing","Lowest")))),""))`
}

func ageFormula() string {
	return `=ARRAYFORMULA(IF(D2:D<>"", DATEDIF(D2:D, TODAY(), "Y"),""))`
}
