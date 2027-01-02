import subprocess
print("Welcome Blackout C2  builder.\n if you want a build client press 1 , if you want build a server press 2")
print("\n(note1 : Please set up the server and obtain the server address before building the implant.)")
print("\n(note2 : Please generate the mTLS certificates before starting the server build, and manually correct the server address (apologies for this; I plan to fix it soon). .)\n")

userinputs = input("implant (1) or server (2)", )
if userinputs == "1":
    end = subprocess.run(
    ["garble build [build flags] [packages] ."],
    cwd="",
    capture_output=True,
    text=True,
    check=False,
    )
    print("buil is ok. go ./impant ")
if userinputs == "2":
    end = subprocess.run(
    [""],
    cwd="./source",
    capture_output=True,
    text=True,
    check=False,
    )
    print("buil is ok. go ./server ")

else :
    print("error write 1 or 2 you write:", userinputs)
