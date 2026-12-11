## Scenario

Ek teammate ne laptop se chalaye gaye ek `curl http://shop.example/menu` ka traffic capture kiya
aur use `~/work/capture.pcap` pe chhod diya. Iske baare mein paanch sawaalon ke jawab do.
Har jawab `~/work/answers/` ke neeche ek file mein jaata hai aur automatically check hota hai.

```bash
cd ~/work
tshark -r capture.pcap
```

Ye kya karta hai: har packet ki ek line print karta hai. Koi bhi task chhoone se pehle ise upar se
neeche tak padho; request ki poori kahani isi mein hai.

## Task 1: packets gino

[[lab-task:1]]

## Task 2: layers chheelo

Wo frame dhoondho jisme HTTP request hai aur uska protocol stack print karo.
Pichhle lesson wala encapsulation dikhega, sabse bahar wali layer pehle.

[[lab-task:2]]

## Task 3: server kaun hai?

Laptop ne pehle DNS se `shop.example` poocha. Jawab se pata chalega ki phir
wo kis address se connect hua.

[[lab-task:3]]

## Task 4: laptop ka MAC

MAC addresses Ethernet header mein rehte hain, jo sabse bahar wali layer hai.

[[lab-task:4]]

## Task 5: server ka fingerprint

HTTP response headers batate hain ki kaunse software ne jawab diya.

[[lab-task:5]]

## Tumne abhi kya kiya

Tumne baarah frames mein DNS, TCP three-way handshake, ek HTTP exchange aur TCP close padha,
aur wahi exact fields nikaale jo analyst report karta hai. Aage ka har chapter inme se
ek layer pe zoom karta hai.
