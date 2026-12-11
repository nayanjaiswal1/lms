cd /home/labuser/work && python3 -c "
import sys; sys.path.insert(0,'.')
from fixme.redact import redact
a = redact('mail priya.s@example.org now')
assert a == 'mail [EMAIL] now', a
assert redact('pay 4111 1111 1111 1111 ok') == 'pay [CARD] ok'
assert redact('pay 5500-0000-0000-0004.') == 'pay [CARD].'
assert redact('card 4111111111111111') == 'card [CARD]'
assert redact('Order 5531 ships to Pune at 10:09') == 'Order 5531 ships to Pune at 10:09'
"
