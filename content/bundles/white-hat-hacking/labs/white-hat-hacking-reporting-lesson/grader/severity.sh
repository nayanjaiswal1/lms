f=/home/labuser/work/answers/severity.txt; grep -Eiq '^ *F1[ :-]+critical *$' $f && grep -Eiq '^ *F2[ :-]+medium *$' $f
