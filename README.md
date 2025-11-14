# infquery

## What is OSINT?
OSINT, or Open Source Intelligence, refers to the process of collecting and analyzing publically available information to produce actionable intelligence. This can include data from websites, social media, forums, public records and more. The process is widely used in cybersecurity fields, law enforcement, journalism and competitive analysis to gather insights without accessing restricted data.

This tool is a command-line program designed for passive informational gathering. The features of this tool include:

* Searching a full-name (First name, Last name, Address, Phone number)
* Searching an IP (City, Region, Country, ISP, Lat/Lon)
* Searching websites with a provided username (YouTube, SoundCloud, LinkedIn, GitHub, Medium)

## Installation
```1. Clone repository with:
git clone https://github.com/SannusGitHub/infquery
cd infquery
```

## Usage
```2. Run the project by doing either of the commands:
go run main.go (-fn/-ip/-u) "(input)"
./infquery (-fn/-ip/-u) "(input)"
```

### Full name Search (-fn)
To search for a full name, use the following:
```
./infquery -fn "John Doe"
```

The output will be similar to the following:
```
First name: John
Last name: Doe
Address: 2768 Istiklal Cd, Kars, 63124
Number: +(655)-545-9568

Saved in result.txt
```

The current implementation uses a fake data generator to provide results, as there
is no publically available nor reliable databases that can be used for free.

### IP Address Search (-ip)
To search using an IP, use the following:
```
./infquery -ip "127.0.0.1"
```

The output will be similar to the following:
```
City: Tallinn 
Region: Harjumaa
Country: Estonia
ISP: Starman
City Lat/Lon: 59.438099 / 24.736900

Saved in result.txt
```

### Username Search (-u)
To search using usernames, use the following:
```
./infquery -u "TheLegend27"
```

The output will be similar to the following:
```
LinkedIn: no
GitHub: yes
Medium: yes
YouTube: yes
SoundCloud: yes

Saved in result.txt
```