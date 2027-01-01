# The network

| Port | Who opens it | For | When |
| --- | --- | --- | --- |
| TCP 4390 (`--port`) | this program | The pages | Always. Only this computer, unless `--lan` |
| TCP 2310 | JudoShiai | Weights, matches, results. We connect to it | Always, except in `--demo` |
| TCP 2310 | this program | The same, when it is the main program | While a competition is open. Others reach it only with `--lan` |
| TCP 8088 | JudoShiai | The bracket on the info board, when it is chosen | When a screen shows it |
| UDP 1900, 239.255.255.250 | everyone | Finding JudoShiai | Not with `--judoshiai`, not in `--demo` |
| TCP 2312, 2313, ... | this program | Programs that listen to a JudoTimer, one port for each mat with a clock | Others reach it only with `--lan` |
| TCP 443, `compdesk.app` | this program, out to the internet | The results on the web | Only when *Show the results on the web* is on and somebody has pressed *Send the code*. Never in `--demo` |

Nothing else is sent to the internet, and nothing at all from the start. The hall works without the internet:
what the audience has not seen yet is sent when it is back. `--cloud` chooses another address, for tests.

## If a tablet cannot open the page

1. Start with `--lan`. Without it the program answers its own computer only.
2. Let it through the computer's firewall: TCP 4390, and TCP 2310 if other programs are to use a competition
   that is open here.
3. Use the computer's address, `http://192.168.1.20:4390`. The program refuses names it does not know:
   to open it as `http://hall:4390`, start it with `--name hall`.
4. The network for guests often keeps devices apart. Use the organiser's own.

## If JudoShiai is not found

The lamp is yellow while the program looks, and red when an address does not answer. Computers on different
networks do not hear each other: use `--judoshiai` with the address, or *Communication node* under
Preferences.
