# Security

Please do not report a security problem in an open issue. Use **Security > Report a vulnerability** in this
repository. We answer as soon as we can. Only the newest version gets fixes.

Known, and not faults:

- With `--lan`, anyone on the same network can open the pages, change the settings and run a clock. Only the
  main program needs a password there. It goes over the network as it is, since the pages have no encryption.
- The programs of JudoShiai have no password between them. Anyone on that network can pose as one.

So use a network of your own for the competition, not the audience's, and never open the ports to the
internet. Without `--lan` only the computer itself can open the pages.
